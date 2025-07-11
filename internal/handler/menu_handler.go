package handler

import (
	"hot-coffee/internal/service"
)

// MenuItemHandler handles HTTP requests for menu items.
type menuHandler struct {
	menuService service.MenuItemService
}

// NewMenuItemHandler creates a new MenuItemHandler instance.
func NewMenuItemHandler(s service.MenuItemService) MenuItemHandler {
	return &menuHandler{
		menuService: s,
	}
}

// TODO: Implement MenuItemHandler methods (AddMenuItem, GetAllMenuItems, etc.)
