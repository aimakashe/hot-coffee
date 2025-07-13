package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"hot-coffee/internal/service"
	"hot-coffee/models"
)

// MenuHandler обрабатывает HTTP-запросы, связанные с меню.
type MenuHandler struct {
	service service.MenuService
	log     *slog.Logger
}

// NewMenuHandler создает новый экземпляр хендлера меню.
func NewMenuHandler(s service.MenuService, log *slog.Logger) *MenuHandler {
	return &MenuHandler{
		service: s,
		log:     log,
	}
}

// RegisterRoutes регистрирует все эндпоинты для меню в роутере.
func (h *MenuHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /menu", h.GetAllMenuItems)
	mux.HandleFunc("GET /menu/{id}", h.GetMenuItemByID)
	mux.HandleFunc("POST /menu", h.CreateMenuItem)
	mux.HandleFunc("PUT /menu/{id}", h.UpdateMenuItem)
	mux.HandleFunc("DELETE /menu/{id}", h.DeleteMenuItem)
}

// GetAllMenuItems обрабатывает запрос на получение всех пунктов меню.
func (h *MenuHandler) GetAllMenuItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.GetAllMenuItems()
	if err != nil {
		h.log.Error("Failed to get all menu items", "error", err)
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, items)
}

// GetMenuItemByID обрабатывает запрос на получение одного пункта меню по ID.
func (h *MenuHandler) GetMenuItemByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := h.service.GetMenuItemByID(id)
	if err != nil {
		h.log.Error("Failed to get menu item by id", "id", id, "error", err)
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, item)
}

// CreateMenuItem обрабатывает запрос на создание нового пункта меню.
func (h *MenuHandler) CreateMenuItem(w http.ResponseWriter, r *http.Request) {
	var newItem models.MenuItem
	if err := json.NewDecoder(r.Body).Decode(&newItem); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	createdItem, err := h.service.AddMenuItem(newItem)
	if err != nil {
		h.log.Error("Failed to create menu item", "error", err)
		HandleError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusCreated, createdItem)
}

// UpdateMenuItem обрабатывает запрос на обновление пункта меню.
func (h *MenuHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var updatedItem models.MenuItem
	if err := json.NewDecoder(r.Body).Decode(&updatedItem); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if updatedItem.ID != id {
		RespondWithError(w, http.StatusBadRequest, "Mismatched menu item ID in URL and body")
		return
	}

	item, err := h.service.UpdateMenuItem(updatedItem)
	if err != nil {
		h.log.Error("Failed to update menu item", "id", id, "error", err)
		HandleError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusOK, item)
}

// DeleteMenuItem обрабатывает запрос на удаление пункта меню.
func (h *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.service.DeleteMenuItem(id); err != nil {
		h.log.Error("Failed to delete menu item", "id", id, "error", err)
		HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
