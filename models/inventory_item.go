package models

type InventoryItem struct {
	IngredientID string  `json:"ingredient_id"`
	Name         string  `json:"name"`
	Quantity     float64 `json:"quantity"`
	Unit         string  `json:"unit"`
}

func NewInventoryItem(ingredientID, name string, quantity float64, unit string) *InventoryItem {
	return &InventoryItem{
		IngredientID: ingredientID,
		Name:         name,
		Quantity:     quantity,
		Unit:         unit,
	}
}

func (i *InventoryItem) HasSufficientQuantity(required float64) bool {
	return i.Quantity >= required
}

func (i *InventoryItem) Deduct(amount float64) {
	i.Quantity -= amount
	if i.Quantity < 0 {
		i.Quantity = 0
	}
}
