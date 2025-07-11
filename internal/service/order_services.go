package service

import (
	"fmt"
	"hot-coffee/internal/dal"
	"hot-coffee/models"
	"log/slog"
	"time"
)

// OrderService manages order-related business logic.
type orderService struct {
	orderRepo     dal.OrderRepository
	menuRepo      dal.MenuItemRepository
	inventoryRepo dal.InventoryRepository
}

// NewOrderService creates a new OrderService instance.
func NewOrderService(orderRepo dal.OrderRepository, menuRepo dal.MenuItemRepository, inventoryRepo dal.InventoryRepository) OrderService {
	return &orderService{
		orderRepo:     orderRepo,
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

// CreateOrder creates a new order with inventory check and deduction.
func (s *orderService) CreateOrder(order models.Order) (*models.Order, error) {
	slog.Info("Attempting to create new order", "customerName", order.CustomerName)

	// Generate unique ID and set creation time
	order.ID = generateOrderID()
	order.CreatedAt = time.Now().Format(time.RFC3339)
	order.Status = models.OrderStatusOpen

	// 1. Validate order items and check inventory availability
	for _, item := range order.Items {
		menuItem, err := s.menuRepo.GetMenuItemByID(item.ProductID)
		if err != nil {
			slog.Error("Menu item not found for order", "productID", item.ProductID, "error", err)
			return nil, models.ErrMenuItemNotFound // Or a more specific error for invalid product ID
		}

		if menuItem == nil {
			slog.Error("Menu item is nil after lookup", "productID", item.ProductID)
			return nil, fmt.Errorf("internal error: menu item lookup failed for %s", item.ProductID)
		}

		// Check ingredients for each product in the order
		for _, ingredient := range menuItem.Ingredients {
			requiredQuantity := ingredient.Quantity * float64(item.Quantity)
			inventoryItem, err := s.inventoryRepo.GetInventoryItemByID(ingredient.IngredientID)
			if err != nil {
				slog.Error("Ingredient not found in inventory for menu item",
					"ingredientID", ingredient.IngredientID, "menuItem", menuItem.ID, "error", err)
				return nil, fmt.Errorf("ingredient '%s' required for '%s' not found in inventory", ingredient.IngredientID, menuItem.Name)
			}
			if inventoryItem == nil {
				slog.Error("Inventory item is nil after lookup", "ingredientID", ingredient.IngredientID)
				return nil, fmt.Errorf("internal error: inventory item lookup failed for %s", ingredient.IngredientID)
			}

			if !inventoryItem.HasSufficientQuantity(requiredQuantity) {
				slog.Warn("Insufficient inventory for ingredient",
					"ingredientID", ingredient.IngredientID,
					"required", requiredQuantity,
					"available", inventoryItem.Quantity)
				return nil, &models.InsufficientInventoryError{
					IngredientID: inventoryItem.IngredientID,
					Required:     requiredQuantity,
					Available:    inventoryItem.Quantity,
					Unit:         inventoryItem.Unit,
				}
			}
		}
	}

	// 2. Deduct inventory for all items in the order
	// This loop runs only if all checks passed
	for _, item := range order.Items {
		menuItem, _ := s.menuRepo.GetMenuItemByID(item.ProductID) // Already checked for nil above
		for _, ingredient := range menuItem.Ingredients {
			requiredQuantity := ingredient.Quantity * float64(item.Quantity)
			inventoryItem, _ := s.inventoryRepo.GetInventoryItemByID(ingredient.IngredientID) // Already checked for nil above
			inventoryItem.Deduct(requiredQuantity)
			if err := s.inventoryRepo.UpdateInventoryItem(*inventoryItem); err != nil {
				slog.Error("Failed to deduct inventory for ingredient",
					"ingredientID", ingredient.IngredientID, "orderID", order.ID, "error", err)
				return nil, fmt.Errorf("failed to deduct inventory for '%s': %w", ingredient.IngredientID, err)
			}
			slog.Debug("Inventory deducted", "ingredientID", ingredient.IngredientID, "deducted", requiredQuantity)
		}
	}

	// 3. Save the order
	if err := s.orderRepo.CreateOrder(order); err != nil {
		slog.Error("Failed to save new order", "orderID", order.ID, "error", err)
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	slog.Info("Order successfully created and inventory deducted", "orderID", order.ID)
	return &order, nil
}

// GetAllOrders retrieves all orders.
func (s *orderService) GetAllOrders() ([]models.Order, error) {
	slog.Info("Fetching all orders")
	orders, err := s.orderRepo.GetAllOrders()
	if err != nil {
		slog.Error("Failed to retrieve all orders from repository", "error", err)
		return nil, fmt.Errorf("failed to get all orders: %w", err)
	}
	slog.Info("Successfully fetched all orders", "count", len(orders))
	return orders, nil
}

// GetOrderByID retrieves an order by its ID.
func (s *orderService) GetOrderByID(id string) (*models.Order, error) {
	slog.Info("Fetching order by ID", "orderID", id)
	order, err := s.orderRepo.GetOrderByID(id)
	if err != nil {
		slog.Error("Failed to retrieve order by ID from repository", "orderID", id, "error", err)
		return nil, err // Propagate ErrOrderNotFound directly
	}
	slog.Info("Successfully fetched order by ID", "orderID", id)
	return order, nil
}

// UpdateOrder updates an existing order.
func (s *orderService) UpdateOrder(updatedOrder models.Order) (*models.Order, error) {
	slog.Info("Attempting to update order", "orderID", updatedOrder.ID)

	// Retrieve existing order to ensure it exists and to check status
	existingOrder, err := s.orderRepo.GetOrderByID(updatedOrder.ID)
	if err != nil {
		slog.Error("Order not found for update", "orderID", updatedOrder.ID, "error", err)
		return nil, err // Propagate ErrOrderNotFound
	}

	// Only allow updates if the order is 'open'
	if existingOrder.Status != models.OrderStatusOpen {
		slog.Warn("Attempted to update a non-open order", "orderID", updatedOrder.ID, "status", existingOrder.Status)
		return nil, models.ErrInvalidOrderStatus
	}

	// For simplicity, we're assuming full replacement of items.
	// In a real app, you might re-check/adjust inventory if items/quantities change.
	// For now, only status/customer_name might be meaningfully updated this way.
	// A more robust update would consider inventory adjustments for changed items.

	updatedOrder.CreatedAt = existingOrder.CreatedAt // Preserve original creation time
	updatedOrder.Status = existingOrder.Status       // Status changes only via CloseOrder

	if err := s.orderRepo.UpdateOrder(updatedOrder); err != nil {
		slog.Error("Failed to update order in repository", "orderID", updatedOrder.ID, "error", err)
		return nil, fmt.Errorf("failed to update order: %w", err)
	}
	slog.Info("Order successfully updated", "orderID", updatedOrder.ID)
	return &updatedOrder, nil
}

// DeleteOrder deletes an order by its ID.
func (s *orderService) DeleteOrder(id string) error {
	slog.Info("Attempting to delete order", "orderID", id)

	// Retrieve existing order to ensure it exists and to check status
	existingOrder, err := s.orderRepo.GetOrderByID(id)
	if err != nil {
		slog.Error("Order not found for deletion", "orderID", id, "error", err)
		return err // Propagate ErrOrderNotFound
	}

	// Only allow deletion if the order is 'open'
	if existingOrder.Status != models.OrderStatusOpen {
		slog.Warn("Attempted to delete a non-open order", "orderID", id, "status", existingOrder.Status)
		return models.ErrInvalidOrderStatus
	}

	if err := s.orderRepo.DeleteOrder(id); err != nil {
		slog.Error("Failed to delete order from repository", "orderID", id, "error", err)
		return fmt.Errorf("failed to delete order: %w", err)
	}
	slog.Info("Order successfully deleted", "orderID", id)
	return nil
}

// CloseOrder closes an existing order.
func (s *orderService) CloseOrder(id string) (*models.Order, error) {
	slog.Info("Attempting to close order", "orderID", id)

	order, err := s.orderRepo.GetOrderByID(id)
	if err != nil {
		slog.Error("Order not found for closing", "orderID", id, "error", err)
		return nil, err // Propagate ErrOrderNotFound
	}

	if order.Status == models.OrderStatusClosed {
		slog.Warn("Attempted to close an already closed order", "orderID", id)
		return nil, fmt.Errorf("order %s is already closed", id) // More specific error
	}

	order.Status = models.OrderStatusClosed
	if err := s.orderRepo.UpdateOrder(*order); err != nil {
		slog.Error("Failed to update order status to closed", "orderID", id, "error", err)
		return nil, fmt.Errorf("failed to close order: %w", err)
	}
	slog.Info("Order successfully closed", "orderID", id)
	return order, nil
}

// generateOrderID generates a unique order ID
// Moved from models/order.go to be internal to service or common util, if needed.
// For now, keeping it here for simplicity as it's used only by orderService.
func generateOrderID() string {
	return "order_" + time.Now().Format("20060102_150405_999999") // Added microseconds for more uniqueness
}
