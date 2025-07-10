package models

import "fmt"

// APIError represents an API error response
type APIError struct {
	Error string `json:"error"`
}

// NewAPIError creates a new API error
func NewAPIError(message string) *APIError {
	return &APIError{Error: message}
}

// Business logic errors
var (
	ErrOrderNotFound         = fmt.Errorf("order not found")
	ErrMenuItemNotFound      = fmt.Errorf("menu item not found")
	ErrInventoryItemNotFound = fmt.Errorf("inventory item not found")
	ErrInsufficientInventory = fmt.Errorf("insufficient inventory")
	ErrInvalidOrderStatus    = fmt.Errorf("invalid order status")
	ErrInvalidInput          = fmt.Errorf("invalid input")
)

// InsufficientInventoryError represents an error when there's not enough inventory
type InsufficientInventoryError struct {
	IngredientID string
	Required     float64
	Available    float64
	Unit         string
}

func (e *InsufficientInventoryError) Error() string {
	return fmt.Sprintf("insufficient inventory for ingredient '%s'. Required: %.2f%s, Available: %.2f%s",
		e.IngredientID, e.Required, e.Unit, e.Available, e.Unit)
}
