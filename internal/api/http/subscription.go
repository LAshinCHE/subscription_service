package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"subscription_service/internal/models"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// SubscriptionGetRequest модель запроса получение подписки
type SubscriptionGetRequest struct {
	ID uuid.UUID `json:"id"`
}

// SubscriptionGetRequest модель ответа при получение подписки
type SubscriptionGetResponse struct {
	ID          uuid.UUID `json:"id"`
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   string    `json:"start_date"`
	EndDate     *string   `json:"end_date,omitempty"`
}

// SubscriptionCreateRequest модель запроса создания подписки
type SubscriptionCreateRequest struct {
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   string    `json:"start_date"`
	EndDate     *string   `json:"end_date,omitempty"`
}

// SubscriptionCreateResponse модель ответа при создании подписки
type SubscriptionCreateResponse struct {
	ID uuid.UUID `json:"id"`
}

// SubscriptionUpdateRequest модель запроса обновления подписки
type SubscriptionUpdateRequest struct {
	ServiceName *string `json:"service_name,omitempty"`
	Price       *int    `json:"price,omitempty"`
	StartDate   *string `json:"start_date,omitempty"`
	EndDate     *string `json:"end_date,omitempty"`
}

// SubscriptionListResponse модель ответа список подписок
type SubscriptionListResponse struct {
	Items []SubscriptionGetResponse `json:"items"`
	Total int                       `json:"total"`
}

// SubscriptionTotalResponse модель ответа общая стоимость подписок по фильтру
type SubscriptionTotalResponse struct {
	TotalPrice int `json:"total_price"`
}

// GetSubscription godoc
// @Summary Получить подписку
// @Description Получить подписку по ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} SubscriptionGetResponse
// @Failure 400 {string} string "Invalid ID"
// @Failure 500 {string} string "Internal error"
// @Router /subscriptions/{id} [get]
func (h *HTTPHandler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	sub, err := h.subscription.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := SubscriptionGetResponse{
		ID:          sub.ID,
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID,
		StartDate:   sub.StartDate.Format("01-2006"),
	}

	if sub.EndDate != nil {
		end := sub.EndDate.Format("01-2006")
		resp.EndDate = &end
	}

	json.NewEncoder(w).Encode(resp)
}

// CreateSubscription godoc
// @Summary Создать подписку
// @Description Создаёт новую подписку пользователя
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param request body SubscriptionCreateRequest true "Данные подписки"
// @Success 201 {object} SubscriptionCreateResponse
// @Failure 400 {string} string "Bad request"
// @Failure 500 {string} string "Internal error"
// @Router /subscriptions [post]
func (h *HTTPHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	var req SubscriptionCreateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	startT, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	sub := models.Subscription{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   startT,
	}

	id, err := h.subscription.Create(r.Context(), sub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := SubscriptionCreateResponse{ID: id}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}

// GetTotalPrice godoc
// @Summary Подсчёт стоимости подписок
// @Description Считает суммарную стоимость подписок за период
// @Tags subscriptions
// @Produce json
// @Param start_date query string true "Начало периода (MM-YYYY)"
// @Param end_date query string true "Конец периода (MM-YYYY)"
// @Param user_id query string false "User ID"
// @Param service_name query string false "Название сервиса"
// @Success 200 {object} SubscriptionTotalResponse
// @Failure 400 {string} string "Bad request"
// @Failure 500 {string} string "Internal error"
// @Router /subscriptions/total [get]
func (h *HTTPHandler) GetTotalPrice(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	startDate := q.Get("start_date")
	endDate := q.Get("end_date")

	if startDate == "" || endDate == "" {
		http.Error(w, "start_date and end_date are required", http.StatusBadRequest)
		return
	}

	var userID *uuid.UUID
	if v := q.Get("user_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			http.Error(w, "invalid user_id", http.StatusBadRequest)
			return
		}
		userID = &id
	}

	serviceName := q.Get("service_name")

	total, err := h.subscription.GetTotal(
		r.Context(),
		startDate,
		endDate,
		userID,
		serviceName,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := SubscriptionTotalResponse{
		TotalPrice: total,
	}

	_ = json.NewEncoder(w).Encode(resp)
}

// DeleteSubscription godoc
// @Summary Удалить подписку
// @Description Удаляет подписку по ID
// @Tags subscriptions
// @Param id path string true "Subscription ID"
// @Success 204 {string} string "No Content"
// @Failure 400 {string} string "Invalid ID"
// @Failure 500 {string} string "Internal error"
// @Router /subscriptions/{id} [delete]
func (h *HTTPHandler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := h.subscription.Delete(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// UpdateSubscription godoc
// @Summary Обновить подписку
// @Description Обновляет данные подписки
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param request body SubscriptionUpdateRequest true "Обновляемые поля"
// @Success 200 {string} string "OK"
// @Failure 400 {string} string "Invalid request"
// @Failure 500 {string} string "Internal error"
// @Router /subscriptions/{id} [put]
func (h *HTTPHandler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var req SubscriptionUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	usub := models.UpdateSubscription{
		ID:          id,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	if err := h.subscription.Update(r.Context(), usub); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// ListSubscriptions godoc
// @Summary Список подписок
// @Description Получить список подписок с фильтрацией
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "User ID"
// @Param service_name query string false "Название сервиса"
// @Param limit query int false "Лимит"
// @Param offset query int false "Смещение"
// @Success 200 {object} SubscriptionListResponse
// @Failure 500 {string} string "Internal error"
// @Router /subscriptions [get]
func (h *HTTPHandler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	var userID *uuid.UUID
	if v := q.Get("user_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			http.Error(w, "invalid user_id", http.StatusBadRequest)
			return
		}
		userID = &id
	}

	serviceName := q.Get("service_name")

	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	subs, total, err := h.subscription.List(
		r.Context(),
		userID,
		serviceName,
		limit,
		offset,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	items := make([]SubscriptionGetResponse, 0, len(subs))
	for _, sub := range subs {
		resp := SubscriptionGetResponse{
			ID:          sub.ID,
			ServiceName: sub.ServiceName,
			Price:       sub.Price,
			UserID:      sub.UserID,
			StartDate:   sub.StartDate.Format("01-2006"),
		}

		if sub.EndDate != nil {
			end := sub.EndDate.Format("01-2006")
			resp.EndDate = &end
		}

		items = append(items, resp)
	}

	response := SubscriptionListResponse{
		Items: items,
		Total: total,
	}

	_ = json.NewEncoder(w).Encode(response)
}
