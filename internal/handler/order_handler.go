package handler

import (
	"encoding/json"
	"hot-coffee/internal/service"
	"hot-coffee/models"
	"log/slog"
	"net/http"
)

// OrderHandler handles HTTP requests for orders.
type orderHandler struct {
	orderService service.OrderService
}

// NewOrderHandler creates a new OrderHandler instance.
func NewOrderHandler(s service.OrderService) OrderHandler {
	return &orderHandler{
		orderService: s,
	}
}

// CreateOrder handles POST /orders requests.
func (h *orderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	slog.Info("Received request to create order")
	var reqOrder models.Order
	if err := json.NewDecoder(r.Body).Decode(&reqOrder); err != nil {
		slog.Error("Failed to decode request body for CreateOrder", "error", err)
		RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Basic validation: ensure customer name is not empty and items are provided
	if reqOrder.CustomerName == "" {
		slog.Warn("Validation error: Customer name is empty")
		RespondWithError(w, http.StatusBadRequest, "Customer name cannot be empty")
		return
	}
	if len(reqOrder.Items) == 0 {
		slog.Warn("Validation error: Order must contain items")
		RespondWithError(w, http.StatusBadRequest, "Order must contain at least one item")
		return
	}
	for _, item := range reqOrder.Items {
		if item.ProductID == "" || item.Quantity <= 0 {
			slog.Warn("Validation error: Invalid product ID or quantity in order item", "item", item)
			RespondWithError(w, http.StatusBadRequest, "Each order item must have a valid product ID and a positive quantity")
			return
		}
	}

	createdOrder, err := h.orderService.CreateOrder(reqOrder)
	if err != nil {
		slog.Error("Failed to create order through service", "error", err)
		HandleError(w, err) // Use common error handler
		return
	}

	slog.Info("Order created successfully", "orderID", createdOrder.ID)
	RespondWithJSON(w, http.StatusCreated, createdOrder)
}

// GetAllOrders handles GET /orders requests.
func (h *orderHandler) GetAllOrders(w http.ResponseWriter, r *http.Request) {
	slog.Info("Received request to get all orders")
	orders, err := h.orderService.GetAllOrders()
	if err != nil {
		slog.Error("Failed to retrieve all orders from service", "error", err)
		HandleError(w, err)
		return
	}

	slog.Info("Successfully retrieved all orders", "count", len(orders))
	RespondWithJSON(w, http.StatusOK, orders)
}

// GetOrderByID handles GET /orders/{id} requests.
func (h *orderHandler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id") // Go 1.22 feature to get path variables
	slog.Info("Received request to get order by ID", "orderID", orderID)

	if orderID == "" {
		slog.Warn("Validation error: Order ID is empty in path")
		RespondWithError(w, http.StatusBadRequest, "Order ID cannot be empty")
		return
	}

	order, err := h.orderService.GetOrderByID(orderID)
	if err != nil {
		slog.Error("Failed to retrieve order by ID from service", "orderID", orderID, "error", err)
		HandleError(w, err)
		return
	}

	slog.Info("Successfully retrieved order by ID", "orderID", orderID)
	RespondWithJSON(w, http.StatusOK, order)
}

// UpdateOrder handles PUT /orders/{id} requests.
func (h *orderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	slog.Info("Received request to update order", "orderID", orderID)

	if orderID == "" {
		slog.Warn("Validation error: Order ID is empty in path for update")
		RespondWithError(w, http.StatusBadRequest, "Order ID cannot be empty")
		return
	}

	var reqOrder models.Order
	if err := json.NewDecoder(r.Body).Decode(&reqOrder); err != nil {
		slog.Error("Failed to decode request body for UpdateOrder", "orderID", orderID, "error", err)
		RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if reqOrder.ID != "" && reqOrder.ID != orderID {
		slog.Warn("Validation error: Mismatched order ID in path and payload", "pathID", orderID, "payloadID", reqOrder.ID)
		RespondWithError(w, http.StatusBadRequest, "Order ID in path must match ID in request body")
		return
	}
	reqOrder.ID = orderID // Ensure the ID from the path is used

	// Basic validation for updated fields
	if reqOrder.CustomerName == "" {
		slog.Warn("Validation error: Customer name is empty in update request")
		RespondWithError(w, http.StatusBadRequest, "Customer name cannot be empty")
		return
	}
	if len(reqOrder.Items) == 0 {
		slog.Warn("Validation error: Order must contain items in update request")
		RespondWithError(w, http.StatusBadRequest, "Order must contain at least one item")
		return
	}
	for _, item := range reqOrder.Items {
		if item.ProductID == "" || item.Quantity <= 0 {
			slog.Warn("Validation error: Invalid product ID or quantity in update order item", "item", item)
			RespondWithError(w, http.StatusBadRequest, "Each order item must have a valid product ID and a positive quantity")
			return
		}
	}

	updatedOrder, err := h.orderService.UpdateOrder(reqOrder)
	if err != nil {
		slog.Error("Failed to update order through service", "orderID", orderID, "error", err)
		HandleError(w, err)
		return
	}

	slog.Info("Order updated successfully", "orderID", orderID)
	RespondWithJSON(w, http.StatusOK, updatedOrder)
}

// DeleteOrder handles DELETE /orders/{id} requests.
func (h *orderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	slog.Info("Received request to delete order", "orderID", orderID)

	if orderID == "" {
		slog.Warn("Validation error: Order ID is empty in path for delete")
		RespondWithError(w, http.StatusBadRequest, "Order ID cannot be empty")
		return
	}

	if err := h.orderService.DeleteOrder(orderID); err != nil {
		slog.Error("Failed to delete order through service", "orderID", orderID, "error", err)
		HandleError(w, err)
		return
	}

	slog.Info("Order deleted successfully", "orderID", orderID)
	RespondWithJSON(w, http.StatusNoContent, nil) // 204 No Content for successful deletion
}

// CloseOrder handles POST /orders/{id}/close requests.
func (h *orderHandler) CloseOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	slog.Info("Received request to close order", "orderID", orderID)

	if orderID == "" {
		slog.Warn("Validation error: Order ID is empty in path for close")
		RespondWithError(w, http.StatusBadRequest, "Order ID cannot be empty")
		return
	}

	closedOrder, err := h.orderService.CloseOrder(orderID)
	if err != nil {
		slog.Error("Failed to close order through service", "orderID", orderID, "error", err)
		HandleError(w, err)
		return
	}

	slog.Info("Order closed successfully", "orderID", orderID)
	RespondWithJSON(w, http.StatusOK, closedOrder)
}
