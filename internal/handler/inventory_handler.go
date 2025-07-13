package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"hot-coffee/internal/service"
	"hot-coffee/models"
)

// InventoryHandler определяет интерфейс для обработчика инвентаря.
type InventoryHandler interface {
	RegisterRoutes(mux *http.ServeMux)
}

type inventoryHandler struct {
	inventoryService service.InventoryService
}

func NewInventoryHandler(s service.InventoryService) InventoryHandler {
	return &inventoryHandler{
		inventoryService: s,
	}
}

func (h *inventoryHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /inventory", h.GetAllInventoryItems)
	mux.HandleFunc("POST /inventory", h.AddInventoryItem)
	mux.HandleFunc("GET /inventory/{id}", h.GetInventoryItemByID)
	mux.HandleFunc("PUT /inventory/{id}", h.UpdateInventoryItem)
	mux.HandleFunc("DELETE /inventory/{id}", h.DeleteInventoryItem)
}

// ... (остальные методы без изменений)
func (h *inventoryHandler) AddInventoryItem(w http.ResponseWriter, r *http.Request) {
	slog.Info("Received request to add inventory item")
	var reqItem models.InventoryItem
	if err := json.NewDecoder(r.Body).Decode(&reqItem); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if reqItem.IngredientID == "" || reqItem.Name == "" || reqItem.Unit == "" {
		RespondWithError(w, http.StatusBadRequest, "Ingredient ID, Name, and Unit cannot be empty")
		return
	}
	if reqItem.Quantity < 0 {
		RespondWithError(w, http.StatusBadRequest, "Quantity cannot be negative")
		return
	}
	createdItem, err := h.inventoryService.AddInventoryItem(reqItem)
	if err != nil {
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusCreated, createdItem)
}

func (h *inventoryHandler) GetAllInventoryItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.inventoryService.GetAllInventoryItems()
	if err != nil {
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, items)
}

func (h *inventoryHandler) GetInventoryItemByID(w http.ResponseWriter, r *http.Request) {
	ingredientID := r.PathValue("id")
	if ingredientID == "" {
		RespondWithError(w, http.StatusBadRequest, "Ingredient ID cannot be empty")
		return
	}
	item, err := h.inventoryService.GetInventoryItemByID(ingredientID)
	if err != nil {
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, item)
}

func (h *inventoryHandler) UpdateInventoryItem(w http.ResponseWriter, r *http.Request) {
	ingredientID := r.PathValue("id")
	if ingredientID == "" {
		RespondWithError(w, http.StatusBadRequest, "Ingredient ID cannot be empty")
		return
	}
	var reqItem models.InventoryItem
	if err := json.NewDecoder(r.Body).Decode(&reqItem); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if reqItem.IngredientID != "" && reqItem.IngredientID != ingredientID {
		RespondWithError(w, http.StatusBadRequest, "Ingredient ID in path must match ID in request body")
		return
	}
	reqItem.IngredientID = ingredientID
	if reqItem.Name == "" || reqItem.Unit == "" {
		RespondWithError(w, http.StatusBadRequest, "Name and Unit cannot be empty")
		return
	}
	if reqItem.Quantity < 0 {
		RespondWithError(w, http.StatusBadRequest, "Quantity cannot be negative")
		return
	}
	updatedItem, err := h.inventoryService.UpdateInventoryItem(reqItem)
	if err != nil {
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, updatedItem)
}

func (h *inventoryHandler) DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {
	ingredientID := r.PathValue("id")
	if ingredientID == "" {
		RespondWithError(w, http.StatusBadRequest, "Ingredient ID cannot be empty")
		return
	}
	if err := h.inventoryService.DeleteInventoryItem(ingredientID); err != nil {
		HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
