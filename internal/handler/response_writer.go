package handler

import (
	"encoding/json"
	"errors"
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
	slog.Error("Handling application error", "error", err)

	var insufficientInventoryErr *models.InsufficientInventoryError
	// Используем errors.As() для проверки обернутых ошибок
	if errors.As(err, &insufficientInventoryErr) {
		RespondWithError(w, http.StatusBadRequest, insufficientInventoryErr.Error())
		return
	}

	// Проверяем остальные ошибки
	switch {
	case errors.Is(err, models.ErrOrderNotFound),
		errors.Is(err, models.ErrMenuItemNotFound),
		errors.Is(err, models.ErrInventoryItemNotFound):
		RespondWithError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, models.ErrInvalidInput),
		errors.Is(err, models.ErrInvalidOrderStatus):
		RespondWithError(w, http.StatusBadRequest, err.Error())
	default:
		// Для всех остальных, непредвиденных ошибок
		RespondWithError(w, http.StatusInternalServerError, "Internal server error")
	}
}
