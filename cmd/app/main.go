// @title Subscription Service API
// @version 1.0
// @description API for managing user subscriptions
// @host localhost:8080
// @BasePath /

package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"subscription-service/internal/config"
	"subscription-service/internal/logger"
	"subscription-service/internal/repository"
	"subscription-service/internal/router"
	"syscall"
	"time"

	"go.uber.org/zap"
)

func main() {
	// Загружаем конфиг
	cfg := config.Load()

	// Инициализируем логгер
	log := logger.New(cfg.LogLevel, cfg.AppName)
	defer log.Sync()

	log.Info("Starting subscription service",
		zap.String("app_name", cfg.AppName),
		zap.String("log_level", cfg.LogLevel),
	)

	// Строка подключения к БД
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	// Подключаемся к БД
	repo, err := repository.NewPostgresRepo(connStr, log)
	if err != nil {
		log.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer repo.Close()

	log.Info("Database connected successfully")

	// Создаём роутер
	r := router.New(repo, log)

	// Сервер
	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}

	// Запуск в горутине
	go func() {
		log.Info("Server starting", zap.String("port", cfg.ServerPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown", zap.Error(err))
	}

	log.Info("Server exited")
}
