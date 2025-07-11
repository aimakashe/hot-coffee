package handler

import "net/http"

// OrderHandler defines the interface for handling order HTTP requests.
type OrderHandler interface {
	CreateOrder(w http.ResponseWriter, r *http.Request)
	GetAllOrders(w http.ResponseWriter, r *http.Request)
	GetOrderByID(w http.ResponseWriter, r *http.Request)
	UpdateOrder(w http.ResponseWriter, r *http.Request)
	DeleteOrder(w http.ResponseWriter, r *http.Request)
	CloseOrder(w http.ResponseWriter, r *http.Request)
}

// MenuItemHandler defines the interface for handling menu item HTTP requests.
type MenuItemHandler interface {
	AddMenuItem(w http.ResponseWriter, r *http.Request)
	GetAllMenuItems(w http.ResponseWriter, r *http.Request)
	GetMenuItemByID(w http.ResponseWriter, r *http.Request)
	UpdateMenuItem(w http.ResponseWriter, r *http.Request)
	DeleteMenuItem(w http.ResponseWriter, r *http.Request)
}

// InventoryHandler defines the interface for handling inventory HTTP requests.
type InventoryHandler interface {
	AddInventoryItem(w http.ResponseWriter, r *http.Request)
	GetAllInventoryItems(w http.ResponseWriter, r *http.Request)
	GetInventoryItemByID(w http.ResponseWriter, r *http.Request)
	UpdateInventoryItem(w http.ResponseWriter, r *http.Request)
	DeleteInventoryItem(w http.ResponseWriter, r *http.Request)
}

// ReportHandler defines the interface for handling report HTTP requests.
type ReportHandler interface {
	GetTotalSales(w http.ResponseWriter, r *http.Request)
	GetPopularItems(w http.ResponseWriter, r *http.Request)
}
