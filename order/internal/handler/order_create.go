package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"order-5/internal/entities"
	"order-5/internal/handler/dto"
)

func (h *Handler) OrderCreate(w http.ResponseWriter, r *http.Request) {
	var order dto.OrderCreateDTO

	err := json.NewDecoder(r.Body).Decode(&order)
	if err != nil {
		slog.Error("error decoding order create request", "err", err)
		http.Error(w, "invalid body", http.StatusBadRequest)
		return // остановись говорит
	}

	err = order.Validate()
	if err != nil {
		slog.Error("error validating request", "err", err)
		http.Error(w, "invalid amount", http.StatusBadRequest)
		return // остановись говорит
	}
	// маппинг DTO -> entity
	orderEntity := entities.Order{
		Amount: order.Amount,
	}
	id, err := h.svc.OrderCreate(orderEntity)
	if err != nil {
		slog.Error("error creating order", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// ответ клиенту об успешном создании заказа
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(dto.OrderCreateResponse{ID: id})
	if err != nil {
		slog.Error("error encoding response", "err", err)
	}
}
