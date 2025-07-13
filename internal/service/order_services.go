package service

import (
	"fmt"
	"hot-coffee/internal/dal"
	"hot-coffee/models"
	"log/slog"
	"time"
)

type orderService struct {
	orderRepo dal.OrderRepository
	// ИСПРАВЛЕНО: было dal.MenuItemRepository
	menuRepo      dal.MenuRepository
	inventoryRepo dal.InventoryRepository
}

// ИСПРАВЛЕНО: было dal.MenuItemRepository
func NewOrderService(orderRepo dal.OrderRepository, menuRepo dal.MenuRepository, inventoryRepo dal.InventoryRepository) OrderService {
	return &orderService{
		orderRepo:     orderRepo,
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

// ... остальной код файла order_service.go остается без изменений ...
func (s *orderService) CreateOrder(order models.Order) (*models.Order, error) {
	slog.Info("Attempting to create new order", "customerName", order.CustomerName)

	order.ID = generateOrderID()
	order.CreatedAt = time.Now().Format(time.RFC3339)
	order.Status = models.OrderStatusOpen

	for _, item := range order.Items {
		menuItem, err := s.menuRepo.GetByID(item.ProductID)
		if err != nil {
			return nil, models.ErrMenuItemNotFound
		}

		for _, ingredient := range menuItem.Ingredients {
			requiredQuantity := ingredient.Quantity * float64(item.Quantity)
			inventoryItem, err := s.inventoryRepo.GetByID(ingredient.IngredientID)
			if err != nil {
				return nil, fmt.Errorf("ingredient '%s' not found", ingredient.IngredientID)
			}
			if !inventoryItem.HasSufficientQuantity(requiredQuantity) {
				return nil, &models.InsufficientInventoryError{
					IngredientID: inventoryItem.IngredientID, Required: requiredQuantity, Available: inventoryItem.Quantity, Unit: inventoryItem.Unit,
				}
			}
		}
	}

	for _, item := range order.Items {
		menuItem, _ := s.menuRepo.GetByID(item.ProductID)
		for _, ingredient := range menuItem.Ingredients {
			requiredQuantity := ingredient.Quantity * float64(item.Quantity)
			inventoryItem, _ := s.inventoryRepo.GetByID(ingredient.IngredientID)
			inventoryItem.Deduct(requiredQuantity)
			if err := s.inventoryRepo.Update(*inventoryItem); err != nil {
				return nil, fmt.Errorf("failed to deduct inventory for '%s': %w", ingredient.IngredientID, err)
			}
		}
	}

	if err := s.orderRepo.Create(order); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	slog.Info("Order successfully created", "orderID", order.ID)
	return &order, nil
}

func (s *orderService) GetAllOrders() ([]models.Order, error) {
	return s.orderRepo.GetAll()
}

func (s *orderService) GetOrderByID(id string) (*models.Order, error) {
	return s.orderRepo.GetByID(id)
}

func (s *orderService) UpdateOrder(updatedOrder models.Order) (*models.Order, error) {
	existingOrder, err := s.orderRepo.GetByID(updatedOrder.ID)
	if err != nil {
		return nil, err
	}
	if existingOrder.Status != models.OrderStatusOpen {
		return nil, models.ErrInvalidOrderStatus
	}
	updatedOrder.CreatedAt = existingOrder.CreatedAt
	updatedOrder.Status = existingOrder.Status

	if err := s.orderRepo.Update(updatedOrder); err != nil {
		return nil, fmt.Errorf("failed to update order: %w", err)
	}
	return &updatedOrder, nil
}

func (s *orderService) DeleteOrder(id string) error {
	existingOrder, err := s.orderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if existingOrder.Status != models.OrderStatusOpen {
		return models.ErrInvalidOrderStatus
	}
	return s.orderRepo.Delete(id)
}

func (s *orderService) CloseOrder(id string) (*models.Order, error) {
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if order.Status == models.OrderStatusClosed {
		return nil, fmt.Errorf("order %s is already closed", id)
	}
	order.Status = models.OrderStatusClosed
	if err := s.orderRepo.Update(*order); err != nil {
		return nil, fmt.Errorf("failed to close order: %w", err)
	}
	return order, nil
}

func generateOrderID() string {
	return "order_" + time.Now().Format("20060102_150405.999999")
}
