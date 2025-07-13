package models

// MenuItem represents a menu item in the coffee shop
type MenuItem struct {
	ID          string               `json:"product_id"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Price       float64              `json:"price"`
	Ingredients []MenuItemIngredient `json:"ingredients"`
}

// MenuItemIngredient represents an ingredient required for a menu item
type MenuItemIngredient struct {
	IngredientID string  `json:"ingredient_id"`
	Quantity     float64 `json:"quantity"`
}

// PopularMenuItem представляет собой пункт меню в отчете о популярности.
type PopularMenuItem struct {
	ID         string `json:"product_id"`
	Name       string `json:"name"`
	SalesCount int    `json:"sales_count"`
}

// NewMenuItem creates a new menu item
func NewMenuItem(id, name, description string, price float64, ingredients []MenuItemIngredient) *MenuItem {
	return &MenuItem{
		ID:          id,
		Name:        name,
		Description: description,
		Price:       price,
		Ingredients: ingredients,
	}
}
