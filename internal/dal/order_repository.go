package dal

import (
	"hot-coffee/models"
)

type orderRepository struct {
	filePath string
}

func NewOrderRepository(filePath string) OrderRepository {
	return &orderRepository{filePath: filePath}
}

func (r *orderRepository) GetAll() ([]models.Order, error) {
	var orders []models.Order
	err := LoadFromJSONFile(r.filePath, &orders)
	return orders, err
}

func (r *orderRepository) GetByID(id string) (*models.Order, error) {
	orders, err := r.GetAll()
	if err != nil {
		return nil, err
	}
	for i := range orders {
		if orders[i].ID == id {
			return &orders[i], nil
		}
	}
	return nil, models.ErrOrderNotFound
}

func (r *orderRepository) Create(order models.Order) error {
	orders, err := r.GetAll()
	if err != nil {
		return err
	}
	orders = append(orders, order)
	return SaveToJSONFile(r.filePath, orders)
}

func (r *orderRepository) Update(updatedOrder models.Order) error {
	orders, err := r.GetAll()
	if err != nil {
		return err
	}
	found := false
	for i, order := range orders {
		if order.ID == updatedOrder.ID {
			orders[i] = updatedOrder
			found = true
			break
		}
	}
	if !found {
		return models.ErrOrderNotFound
	}
	return SaveToJSONFile(r.filePath, orders)
}

func (r *orderRepository) Delete(id string) error {
	orders, err := r.GetAll()
	if err != nil {
		return err
	}
	var newOrders []models.Order
	found := false
	for _, order := range orders {
		if order.ID == id {
			found = true
			continue
		}
		newOrders = append(newOrders, order)
	}
	if !found {
		return models.ErrOrderNotFound
	}
	return SaveToJSONFile(r.filePath, newOrders)
}

func (r *orderRepository) ClearAll() error {
	emptyOrders := make([]models.Order, 0)
	return SaveToJSONFile(r.filePath, emptyOrders)
}
