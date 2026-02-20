package handler

import (
	"encoding/json"
	"net/http"
	"subscription-service/internal/model"
	"subscription-service/internal/repository"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SubscriptionHandler struct {
	repo *repository.PostgresRepo
	log  *zap.Logger
}

func NewSubscriptionHandler(repo *repository.PostgresRepo, log *zap.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{
		repo: repo,
		log:  log,
	}
}

// CreateSubscription создаёт новую подписку
// @Summary Создать подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body model.CreateSubscriptionRequest true "Данные подписки"
// @Success 201 {object} model.Subscription
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.Warn("Invalid request body", zap.Error(err))
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	h.log.Info("Creating subscription",
		zap.String("service_name", req.ServiceName),
		zap.Int("price", req.Price),
		zap.String("user_id", req.UserID),
	)

	// Валидация
	if req.ServiceName == "" || req.Price <= 0 || req.UserID == "" || req.StartDate == "" {
		h.log.Warn("Missing required fields")
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}

	// Парсинг UUID
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		h.log.Warn("Invalid user_id format", zap.Error(err))
		http.Error(w, "invalid user_id format", http.StatusBadRequest)
		return
	}

	// Парсинг даты начала (MM-YYYY)
	startDate, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		h.log.Warn("Invalid start_date format", zap.Error(err))
		http.Error(w, "invalid start_date format, expected MM-YYYY", http.StatusBadRequest)
		return
	}

	// Парсинг даты окончания (если есть)
	var endDate *time.Time
	if req.EndDate != "" {
		parsed, err := time.Parse("01-2006", req.EndDate)
		if err != nil {
			h.log.Warn("Invalid end_date format", zap.Error(err))
			http.Error(w, "invalid end_date format, expected MM-YYYY", http.StatusBadRequest)
			return
		}
		endDate = &parsed
	}

	sub := &model.Subscription{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	if err := h.repo.Create(sub); err != nil {
		h.log.Error("Failed to create subscription", zap.Error(err))
		http.Error(w, "failed to create subscription", http.StatusInternalServerError)
		return
	}

	h.log.Info("Subscription created", zap.String("id", sub.ID.String()))
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

// GetSubscriptionByID возвращает подписку по ID
// @Summary Получить подписку по ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "UUID подписки"
// @Success 200 {object} model.Subscription
// @Failure 400 {string} string
// @Failure 404 {string} string
// @Failure 500 {string} string
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.log.Warn("Invalid id format", zap.Error(err))
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	h.log.Info("Getting subscription", zap.String("id", id.String()))

	sub, err := h.repo.GetByID(id)
	if err != nil {
		if err.Error() == "subscription not found" {
			h.log.Warn("Subscription not found", zap.String("id", id.String()))
			http.Error(w, "subscription not found", http.StatusNotFound)
			return
		}
		h.log.Error("Failed to get subscription", zap.Error(err))
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(sub)
}

// UpdateSubscription обновляет подписку
// @Summary Обновить подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "UUID подписки"
// @Param subscription body model.UpdateSubscriptionRequest true "Данные для обновления"
// @Success 200 {object} map[string]string
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.log.Warn("Invalid id format", zap.Error(err))
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	var req model.UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.Warn("Invalid request body", zap.Error(err))
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	h.log.Info("Updating subscription", zap.String("id", id.String()))

	updates := make(map[string]interface{})

	if req.ServiceName != nil {
		updates["service_name"] = *req.ServiceName
	}
	if req.Price != nil {
		if *req.Price <= 0 {
			h.log.Warn("Price must be positive")
			http.Error(w, "price must be positive", http.StatusBadRequest)
			return
		}
		updates["price"] = *req.Price
	}
	if req.StartDate != nil {
		startDate, err := time.Parse("01-2006", *req.StartDate)
		if err != nil {
			h.log.Warn("Invalid start_date format", zap.Error(err))
			http.Error(w, "invalid start_date format", http.StatusBadRequest)
			return
		}
		updates["start_date"] = startDate
	}
	if req.EndDate != nil {
		if *req.EndDate == "" {
			updates["end_date"] = nil
		} else {
			endDate, err := time.Parse("01-2006", *req.EndDate)
			if err != nil {
				h.log.Warn("Invalid end_date format", zap.Error(err))
				http.Error(w, "invalid end_date format", http.StatusBadRequest)
				return
			}
			updates["end_date"] = endDate
		}
	}

	if len(updates) == 0 {
		h.log.Warn("No fields to update")
		http.Error(w, "no fields to update", http.StatusBadRequest)
		return
	}

	if err := h.repo.Update(id, updates); err != nil {
		h.log.Error("Failed to update subscription", zap.Error(err))
		http.Error(w, "failed to update subscription", http.StatusInternalServerError)
		return
	}

	h.log.Info("Subscription updated", zap.String("id", id.String()))
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

// DeleteSubscription удаляет подписку
// @Summary Удалить подписку
// @Tags subscriptions
// @Param id path string true "UUID подписки"
// @Success 204
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.log.Warn("Invalid id format", zap.Error(err))
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	h.log.Info("Deleting subscription", zap.String("id", id.String()))

	if err := h.repo.Delete(id); err != nil {
		h.log.Error("Failed to delete subscription", zap.Error(err))
		http.Error(w, "failed to delete subscription", http.StatusInternalServerError)
		return
	}

	h.log.Info("Subscription deleted", zap.String("id", id.String()))
	w.WriteHeader(http.StatusNoContent)
}

// ListSubscriptions возвращает все подписки
// @Summary Список всех подписок
// @Tags subscriptions
// @Produce json
// @Success 200 {array} model.Subscription
// @Failure 500 {string} string
// @Router /subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	h.log.Info("Listing all subscriptions")

	subs, err := h.repo.List()
	if err != nil {
		h.log.Error("Failed to list subscriptions", zap.Error(err))
		http.Error(w, "failed to list subscriptions", http.StatusInternalServerError)
		return
	}

	h.log.Info("Retrieved subscriptions", zap.Int("count", len(subs)))
	json.NewEncoder(w).Encode(subs)
}

// GetSummary возвращает сумму подписок за период
// @Summary Подсчёт суммы подписок
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "ID пользователя"
// @Param service_name query string false "Название сервиса"
// @Param start_date query string false "Начало периода (MM-YYYY)"
// @Param end_date query string false "Конец периода (MM-YYYY)"
// @Success 200 {object} map[string]int
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /subscriptions/summary [get]
func (h *SubscriptionHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	h.log.Info("Calculating summary", zap.Any("query", query))

	var userID *uuid.UUID
	if uidStr := query.Get("user_id"); uidStr != "" {
		uid, err := uuid.Parse(uidStr)
		if err != nil {
			h.log.Warn("Invalid user_id format", zap.Error(err))
			http.Error(w, "invalid user_id format", http.StatusBadRequest)
			return
		}
		userID = &uid
	}

	serviceName := query.Get("service_name")
	var serviceNamePtr *string
	if serviceName != "" {
		serviceNamePtr = &serviceName
	}

	var startDate, endDate *time.Time
	if startStr := query.Get("start_date"); startStr != "" {
		parsed, err := time.Parse("01-2006", startStr)
		if err != nil {
			h.log.Warn("Invalid start_date format", zap.Error(err))
			http.Error(w, "invalid start_date format", http.StatusBadRequest)
			return
		}
		startDate = &parsed
	}
	if endStr := query.Get("end_date"); endStr != "" {
		parsed, err := time.Parse("01-2006", endStr)
		if err != nil {
			h.log.Warn("Invalid end_date format", zap.Error(err))
			http.Error(w, "invalid end_date format", http.StatusBadRequest)
			return
		}
		endDate = &parsed
	}

	total, err := h.repo.GetSummary(userID, serviceNamePtr, startDate, endDate)
	if err != nil {
		h.log.Error("Failed to calculate summary", zap.Error(err))
		http.Error(w, "failed to calculate summary", http.StatusInternalServerError)
		return
	}

	h.log.Info("Summary calculated", zap.Int("total", total))
	json.NewEncoder(w).Encode(map[string]int{"total": total})
}
