package service

import (
	"hot-coffee/internal/dal"
)

// MenuItemService manages menu item-related business logic.
type menuService struct {
	menuRepo dal.MenuItemRepository
}

// NewMenuItemService creates a new MenuItemService instance.
func NewMenuItemService(menuRepo dal.MenuItemRepository) MenuItemService {
	return &menuService{
		menuRepo: menuRepo,
	}
}

// TODO: Implement MenuItemService methods (GetAllMenuItems, AddMenuItem, etc.)
