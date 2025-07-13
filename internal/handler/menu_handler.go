package handler

import (
	"encoding/json"
	"hot-coffee/internal/service"
	"hot-coffee/models"
	"log/slog"
	"net/http"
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

// respondWithError отправляет стандартизированный JSON-ответ с ошибкой.
func (h *MenuHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

// respondWithJSON отправляет JSON-ответ.
func (h *MenuHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		h.log.Error("Failed to marshal JSON response", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// GetAllMenuItems обрабатывает запрос на получение всех пунктов меню.
func (h *MenuHandler) GetAllMenuItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.GetAllMenuItems()
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Could not retrieve menu items")
		return
	}
	h.respondWithJSON(w, http.StatusOK, items)
}

// GetMenuItemByID обрабатывает запрос на получение одного пункта меню по ID.
func (h *MenuHandler) GetMenuItemByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := h.service.GetMenuItemByID(id)
	if err != nil {
		if err == models.ErrMenuItemNotFound {
			h.respondWithError(w, http.StatusNotFound, "Menu item not found")
		} else {
			h.respondWithError(w, http.StatusInternalServerError, "Could not retrieve menu item")
		}
		return
	}
	h.respondWithJSON(w, http.StatusOK, item)
}

// CreateMenuItem обрабатывает запрос на создание нового пункта меню.
func (h *MenuHandler) CreateMenuItem(w http.ResponseWriter, r *http.Request) {
	var newItem models.MenuItem
	if err := json.NewDecoder(r.Body).Decode(&newItem); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := h.service.AddMenuItem(newItem); err != nil {
		// Здесь можно добавить более детальную обработку ошибок от сервиса
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondWithJSON(w, http.StatusCreated, newItem)
}

// UpdateMenuItem обрабатывает запрос на обновление пункта меню.
func (h *MenuHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var updatedItem models.MenuItem
	if err := json.NewDecoder(r.Body).Decode(&updatedItem); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Убедимся, что ID в URL совпадает с ID в теле запроса
	if updatedItem.ID != id {
		h.respondWithError(w, http.StatusBadRequest, "Mismatched menu item ID")
		return
	}

	if err := h.service.UpdateMenuItem(updatedItem); err != nil {
		if err == models.ErrMenuItemNotFound {
			h.respondWithError(w, http.StatusNotFound, "Menu item not found")
		} else {
			h.respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	h.respondWithJSON(w, http.StatusOK, updatedItem)
}

// DeleteMenuItem обрабатывает запрос на удаление пункта меню.
func (h *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.service.DeleteMenuItem(id); err != nil {
		if err == models.ErrMenuItemNotFound {
			h.respondWithError(w, http.StatusNotFound, "Menu item not found")
		} else {
			h.respondWithError(w, http.StatusInternalServerError, "Could not delete menu item")
		}
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204 No Content - успешное удаление
}