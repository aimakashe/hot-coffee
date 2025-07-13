package handler

import (
	"encoding/json"
	"hot-coffee/internal/service"
	"hot-coffee/models"
	"net/http"
)

// OrderHandler определяет интерфейс для обработчика заказов.
type OrderHandler interface {
	RegisterRoutes(mux *http.ServeMux)
}

type orderHandler struct {
	orderService service.OrderService
}

func NewOrderHandler(s service.OrderService) OrderHandler {
	return &orderHandler{
		orderService: s,
	}
}

func (h *orderHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /orders", h.CreateOrder)
	mux.HandleFunc("GET /orders", h.GetAllOrders)
	mux.HandleFunc("GET /orders/{id}", h.GetOrderByID)
	mux.HandleFunc("PUT /orders/{id}", h.UpdateOrder)
	mux.HandleFunc("DELETE /orders/{id}", h.DeleteOrder)
	mux.HandleFunc("POST /orders/{id}/close", h.CloseOrder)
}

// ... (остальные методы без изменений)
func (h *orderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var reqOrder models.Order
	if err := json.NewDecoder(r.Body).Decode(&reqOrder); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if reqOrder.CustomerName == "" {
		RespondWithError(w, http.StatusBadRequest, "Customer name cannot be empty")
		return
	}
	if len(reqOrder.Items) == 0 {
		RespondWithError(w, http.StatusBadRequest, "Order must contain at least one item")
		return
	}
	for _, item := range reqOrder.Items {
		if item.ProductID == "" || item.Quantity <= 0 {
			RespondWithError(w, http.StatusBadRequest, "Each order item must have a valid product ID and a positive quantity")
			return
		}
	}
	createdOrder, err := h.orderService.CreateOrder(reqOrder)
	if err != nil {
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusCreated, createdOrder)
}

func (h *orderHandler) GetAllOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orderService.GetAllOrders()
	if err != nil {
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, orders)
}

func (h *orderHandler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	if orderID == "" {
		RespondWithError(w, http.StatusBadRequest, "Order ID cannot be empty")
		return
	}
	order, err := h.orderService.GetOrderByID(orderID)
	if err != nil {
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, order)
}

func (h *orderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	if orderID == "" {
		RespondWithError(w, http.StatusBadRequest, "Order ID cannot be empty")
		return
	}
	var reqOrder models.Order
	if err := json.NewDecoder(r.Body).Decode(&reqOrder); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if reqOrder.ID != "" && reqOrder.ID != orderID {
		RespondWithError(w, http.StatusBadRequest, "Order ID in path must match ID in request body")
		return
	}
	reqOrder.ID = orderID
	if reqOrder.CustomerName == "" {
		RespondWithError(w, http.StatusBadRequest, "Customer name cannot be empty")
		return
	}
	if len(reqOrder.Items) == 0 {
		RespondWithError(w, http.StatusBadRequest, "Order must contain at least one item")
		return
	}
	updatedOrder, err := h.orderService.UpdateOrder(reqOrder)
	if err != nil {
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, updatedOrder)
}

func (h *orderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	if orderID == "" {
		RespondWithError(w, http.StatusBadRequest, "Order ID cannot be empty")
		return
	}
	if err := h.orderService.DeleteOrder(orderID); err != nil {
		HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *orderHandler) CloseOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	if orderID == "" {
		RespondWithError(w, http.StatusBadRequest, "Order ID cannot be empty")
		return
	}
	closedOrder, err := h.orderService.CloseOrder(orderID)
	if err != nil {
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, closedOrder)
}
