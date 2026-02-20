package repository

import (
	"database/sql"
	"fmt"
	"subscription-service/internal/model"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

type PostgresRepo struct {
	db  *sql.DB
	log *zap.Logger
}

func NewPostgresRepo(connStr string, log *zap.Logger) (*PostgresRepo, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping db: %w", err)
	}

	// Создаём таблицу, если её нет
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS subscriptions (
            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
            service_name TEXT NOT NULL,
            price INTEGER NOT NULL CHECK (price > 0),
            user_id UUID NOT NULL,
            start_date DATE NOT NULL,
            end_date DATE
        )
    `)
	if err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	return &PostgresRepo{db: db, log: log}, nil
}

func (r *PostgresRepo) Close() error {
	return r.db.Close()
}

func (r *PostgresRepo) Create(sub *model.Subscription) error {
	query := `
        INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
        VALUES ($1, $2, $3, $4, $5, $6)
    `
	_, err := r.db.Exec(query, sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate)
	if err != nil {
		r.log.Error("Failed to create subscription", zap.Error(err))
		return err
	}
	return nil
}

func (r *PostgresRepo) GetByID(id uuid.UUID) (*model.Subscription, error) {
	var sub model.Subscription
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("subscription not found")
		}
		r.log.Error("Failed to get subscription", zap.Error(err))
		return nil, err
	}
	return &sub, nil
}

func (r *PostgresRepo) Update(id uuid.UUID, updates map[string]interface{}) error {
	query := "UPDATE subscriptions SET "
	args := []interface{}{}
	i := 1

	for field, value := range updates {
		query += fmt.Sprintf("%s = $%d, ", field, i)
		args = append(args, value)
		i++
	}
	query = query[:len(query)-2] // убираем последнюю запятую и пробел
	query += fmt.Sprintf(" WHERE id = $%d", i)
	args = append(args, id)

	_, err := r.db.Exec(query, args...)
	if err != nil {
		r.log.Error("Failed to update subscription", zap.Error(err))
		return err
	}
	return nil
}

func (r *PostgresRepo) Delete(id uuid.UUID) error {
	_, err := r.db.Exec("DELETE FROM subscriptions WHERE id = $1", id)
	if err != nil {
		r.log.Error("Failed to delete subscription", zap.Error(err))
		return err
	}
	return nil
}

func (r *PostgresRepo) List() ([]model.Subscription, error) {
	rows, err := r.db.Query(`SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions`)
	if err != nil {
		r.log.Error("Failed to list subscriptions", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var subs []model.Subscription
	for rows.Next() {
		var sub model.Subscription
		if err := rows.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate); err != nil {
			r.log.Error("Failed to scan subscription", zap.Error(err))
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, nil
}

func (r *PostgresRepo) GetSummary(userID *uuid.UUID, serviceName *string, startDate, endDate *time.Time) (int, error) {
	query := `SELECT COALESCE(SUM(price), 0) FROM subscriptions WHERE 1=1`
	args := []interface{}{}
	i := 1

	if userID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", i)
		args = append(args, *userID)
		i++
	}
	if serviceName != nil {
		query += fmt.Sprintf(" AND service_name = $%d", i)
		args = append(args, *serviceName)
		i++
	}
	if startDate != nil {
		query += fmt.Sprintf(" AND start_date >= $%d", i)
		args = append(args, *startDate)
		i++
	}
	if endDate != nil {
		query += " AND (end_date <= $" + fmt.Sprint(i) + " OR end_date IS NULL)"
		args = append(args, *endDate)
		i++
	}

	var total int
	err := r.db.QueryRow(query, args...).Scan(&total)
	if err != nil {
		r.log.Error("Failed to get summary", zap.Error(err))
		return 0, err
	}
	return total, nil
}
