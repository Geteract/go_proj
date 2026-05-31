package http

import (
	"clean-http-server/internal/model"
	"clean-http-server/internal/service"
	"encoding/json"
	"net/http"
)

type IOrderHandler interface {
	HandleCreateOrder(w http.ResponseWriter, r *http.Request)
	HandleGetOrders(w http.ResponseWriter, r *http.Request)
}

type OrderHandler struct {
	orderService service.IOrderService
}

func NewOrderHandler(orderService service.IOrderService) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
	}
}

// Временная заглушка для user_id (пока без middleware)
// В ЛР5 это будет заменено на получение из JWT
func getUserIDFromContext(r *http.Request) int {
	// Пока возвращаем тестовый ID
	// В ЛР5 здесь будет реальный user_id из токена
	return 1
}

func (h *OrderHandler) HandleCreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(model.ErrorResponse{Error: "Method not allowed"})
		return
	}

	userID := getUserIDFromContext(r)

	order, err := h.orderService.CreateOrder(r.Context(), userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(model.ErrorResponse{Error: err.Error()})
		return
	}

	response := model.OrderResponse{
		ID:        order.ID,
		Status:    order.Status,
		CreatedAt: order.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: order.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *OrderHandler) HandleGetOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(model.ErrorResponse{Error: "Method not allowed"})
		return
	}

	userID := getUserIDFromContext(r)

	orders, err := h.orderService.GetUserOrders(r.Context(), userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(model.ErrorResponse{Error: err.Error()})
		return
	}

	// Конвертация в response формат
	var response []model.OrderResponse
	for _, order := range orders {
		response = append(response, model.OrderResponse{
			ID:        order.ID,
			Status:    order.Status,
			CreatedAt: order.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt: order.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
