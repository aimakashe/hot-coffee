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
// ПРАВИЛЬНО
func (s *orderService) CreateOrder(order models.Order) (*models.Order, error) {
	slog.Info("Attempting to create new order", "customerName", order.CustomerName)

	// ... (генерация ID и времени) ...

	// --- Начало "транзакции" ---
	// Сначала собираем все необходимые изменения инвентаря
	inventoryUpdates := make(map[string]float64)

	for _, item := range order.Items {
		menuItem, err := s.menuRepo.GetByID(item.ProductID)
		if err != nil {
			// Оборачиваем ошибку для корректной обработки в handler
			return nil, fmt.Errorf("%w: product_id '%s'", models.ErrMenuItemNotFound, item.ProductID)
		}

		for _, ingredient := range menuItem.Ingredients {
			requiredQuantity := ingredient.Quantity * float64(item.Quantity)
			inventoryUpdates[ingredient.IngredientID] += requiredQuantity
		}
	}

	// Теперь проверяем и списываем за один проход, чтобы минимизировать race condition
	// В идеале нужна блокировка на все время операции, но мьютекс в DAL частично спасает
	allInventoryItems, err := s.inventoryRepo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("could not load inventory to create order: %w", err)
	}

	inventoryMap := make(map[string]*models.InventoryItem)
	for i := range allInventoryItems {
		inventoryMap[allInventoryItems[i].IngredientID] = &allInventoryItems[i]
	}

	for ingredientID, requiredQuantity := range inventoryUpdates {
		inventoryItem, ok := inventoryMap[ingredientID]
		if !ok {
			return nil, fmt.Errorf("ingredient '%s' not found in inventory", ingredientID)
		}

		if !inventoryItem.HasSufficientQuantity(requiredQuantity) {
			return nil, &models.InsufficientInventoryError{
				IngredientID: inventoryItem.IngredientID,
				Required:     requiredQuantity,
				Available:    inventoryItem.Quantity,
				Unit:         inventoryItem.Unit,
			}
		}
		// Сразу вычитаем, чтобы применить все изменения разом в конце
		inventoryItem.Deduct(requiredQuantity)
	}

	// Применяем все изменения инвентаря
	for _, item := range inventoryMap {
		if err := s.inventoryRepo.Update(*item); err != nil {
			// Это место для "отката" транзакции, но в файловой системе это сложно.
			// Просто возвращаем ошибку, но состояние может быть уже несогласованным.
			return nil, fmt.Errorf("failed to update inventory, order creation cancelled: %w", err)
		}
	}
	// --- Конец "транзакции" ---

	if err := s.orderRepo.Create(order); err != nil {
		return nil, fmt.Errorf("failed to create order after inventory deduction: %w", err)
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
