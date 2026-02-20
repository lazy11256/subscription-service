package router

import (
	"net/http"
	"subscription-service/internal/handler"
	"subscription-service/internal/repository"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"

	_ "subscription-service/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

func New(repo *repository.PostgresRepo, log *zap.Logger) *chi.Mux {
	r := chi.NewRouter()

	// Мидлвары
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	// Кастомный логгер запросов
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Info("Request received",
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
				zap.String("remote_addr", r.RemoteAddr),
			)
			next.ServeHTTP(w, r)
		})
	})

	// Swagger документация
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	h := handler.NewSubscriptionHandler(repo, log)

	r.Route("/subscriptions", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.List)
		r.Get("/summary", h.GetSummary)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetByID)
			r.Put("/", h.Update)
			r.Delete("/", h.Delete)
		})
	})

	return r
}
