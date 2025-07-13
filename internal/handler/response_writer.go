package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"hot-coffee/models" // Adjust import path
)

// RespondWithJSON writes a JSON response with the given status code and payload.
func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		slog.Error("Failed to marshal JSON response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// RespondWithError writes an error response with the given status code and error message.
func RespondWithError(w http.ResponseWriter, code int, message string) {
	slog.Warn("Responding with error", "status", code, "message", message)
	RespondWithJSON(w, code, models.NewAPIError(message))
}

// HandleError maps business logic errors to HTTP status codes and responds accordingly.
func HandleError(w http.ResponseWriter, err error) {
	slog.Error("Handling application error", "error", err) // Log the actual error

	switch err {
	case models.ErrOrderNotFound, models.ErrMenuItemNotFound, models.ErrInventoryItemNotFound:
		RespondWithError(w, http.StatusNotFound, err.Error())
	case models.ErrInvalidInput, models.ErrInvalidOrderStatus:
		RespondWithError(w, http.StatusBadRequest, err.Error())
	case models.ErrInsufficientInventory:
		// Check if it's our custom InsufficientInventoryError to format the message
		if invErr, ok := err.(*models.InsufficientInventoryError); ok {
			RespondWithError(w, http.StatusBadRequest, invErr.Error())
		} else {
			RespondWithError(w, http.StatusBadRequest, err.Error())
		}
	default:
		RespondWithError(w, http.StatusInternalServerError, "Internal server error")
	}
}
