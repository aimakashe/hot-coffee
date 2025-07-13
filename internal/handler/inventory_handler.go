package handler

import (
	"encoding/json"
	"hot-coffee/internal/models"
	"hot-coffee/internal/service"
	"log/slog"
	"net/http"
)

// InventoryHandler handles HTTP requests for inventory items.
type inventoryHandler struct {
	inventoryService service.InventoryService
}

// NewInventoryHandler creates a new InventoryHandler instance.
func NewInventoryHandler(s service.InventoryService) InventoryHandler {
	return &inventoryHandler{
		inventoryService: s,
	}
}

// AddInventoryItem handles POST /inventory requests.
func (h *inventoryHandler) AddInventoryItem(w http.ResponseWriter, r *http.Request) {
	slog.Info("Received request to add inventory item")
	var reqItem models.InventoryItem
	if err := json.NewDecoder(r.Body).Decode(&reqItem); err != nil {
		slog.Error("Failed to decode request body for AddInventoryItem", "error", err)
		RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Basic validation
	if reqItem.IngredientID == "" || reqItem.Name == "" || reqItem.Unit == "" {
		slog.Warn("Validation error: Ingredient ID, Name, or Unit is empty")
		RespondWithError(w, http.StatusBadRequest, "Ingredient ID, Name, and Unit cannot be empty")
		return
	}
	if reqItem.Quantity < 0 {
		slog.Warn("Validation error: Quantity cannot be negative", "quantity", reqItem.Quantity)
		RespondWithError(w, http.StatusBadRequest, "Quantity cannot be negative")
		return
	}

	createdItem, err := h.inventoryService.AddInventoryItem(reqItem)
	if err != nil {
		slog.Error("Failed to add inventory item through service", "error", err)
		HandleError(w, err) // Use common error handler
		return
	}

	slog.Info("Inventory item added successfully", "ingredientID", createdItem.IngredientID)
	RespondWithJSON(w, http.StatusCreated, createdItem)
}

// GetAllInventoryItems handles GET /inventory requests.
func (h *inventoryHandler) GetAllInventoryItems(w http.ResponseWriter, r *http.Request) {
	slog.Info("Received request to get all inventory items")
	items, err := h.inventoryService.GetAllInventoryItems()
	if err != nil {
		slog.Error("Failed to retrieve all inventory items from service", "error", err)
		HandleError(w, err)
		return
	}

	slog.Info("Successfully retrieved all inventory items", "count", len(items))
	RespondWithJSON(w, http.StatusOK, items)
}

// GetInventoryItemByID handles GET /inventory/{id} requests.
func (h *inventoryHandler) GetInventoryItemByID(w http.ResponseWriter, r *http.Request) {
	ingredientID := r.PathValue("id") // Go 1.22 feature to get path variables
	slog.Info("Received request to get inventory item by ID", "ingredientID", ingredientID)

	if ingredientID == "" {
		slog.Warn("Validation error: Ingredient ID is empty in path")
		RespondWithError(w, http.StatusBadRequest, "Ingredient ID cannot be empty")
		return
	}

	item, err := h.inventoryService.GetInventoryItemByID(ingredientID)
	if err != nil {
		slog.Error("Failed to retrieve inventory item by ID from service", "ingredientID", ingredientID, "error", err)
		HandleError(w, err)
		return
	}

	slog.Info("Successfully retrieved inventory item by ID", "ingredientID", ingredientID)
	RespondWithJSON(w, http.StatusOK, item)
}

// UpdateInventoryItem handles PUT /inventory/{id} requests.
func (h *inventoryHandler) UpdateInventoryItem(w http.ResponseWriter, r *http.Request) {
	ingredientID := r.PathValue("id")
	slog.Info("Received request to update inventory item", "ingredientID", ingredientID)

	if ingredientID == "" {
		slog.Warn("Validation error: Ingredient ID is empty in path for update")
		RespondWithError(w, http.StatusBadRequest, "Ingredient ID cannot be empty")
		return
	}

	var reqItem models.InventoryItem
	if err := json.NewDecoder(r.Body).Decode(&reqItem); err != nil {
		slog.Error("Failed to decode request body for UpdateInventoryItem", "ingredientID", ingredientID, "error", err)
		RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if reqItem.IngredientID != "" && reqItem.IngredientID != ingredientID {
		slog.Warn("Validation error: Mismatched ingredient ID in path and payload", "pathID", ingredientID, "payloadID", reqItem.IngredientID)
		RespondWithError(w, http.StatusBadRequest, "Ingredient ID in path must match ID in request body")
		return
	}
	reqItem.IngredientID = ingredientID // Ensure the ID from the path is used

	// Basic validation for updated fields
	if reqItem.Name == "" || reqItem.Unit == "" {
		slog.Warn("Validation error: Name or Unit is empty in update request")
		RespondWithError(w, http.StatusBadRequest, "Name and Unit cannot be empty")
		return
	}
	if reqItem.Quantity < 0 {
		slog.Warn("Validation error: Quantity cannot be negative in update request", "quantity", reqItem.Quantity)
		RespondWithError(w, http.StatusBadRequest, "Quantity cannot be negative")
		return
	}

	updatedItem, err := h.inventoryService.UpdateInventoryItem(reqItem)
	if err != nil {
		slog.Error("Failed to update inventory item through service", "ingredientID", ingredientID, "error", err)
		HandleError(w, err)
		return
	}

	slog.Info("Inventory item updated successfully", "ingredientID", ingredientID)
	RespondWithJSON(w, http.StatusOK, updatedItem)
}

// DeleteInventoryItem handles DELETE /inventory/{id} requests.
func (h *inventoryHandler) DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {
	ingredientID := r.PathValue("id")
	slog.Info("Received request to delete inventory item", "ingredientID", ingredientID)

	if ingredientID == "" {
		slog.Warn("Validation error: Ingredient ID is empty in path for delete")
		RespondWithError(w, http.StatusBadRequest, "Ingredient ID cannot be empty")
		return
	}

	if err := h.inventoryService.DeleteInventoryItem(ingredientID); err != nil {
		slog.Error("Failed to delete inventory item through service", "ingredientID", ingredientID, "error", err)
		HandleError(w, err)
		return
	}

	slog.Info("Inventory item deleted successfully", "ingredientID", ingredientID)
	RespondWithJSON(w, http.StatusNoContent, nil) // 204 No Content for successful deletion
}
