package handler

import (
	"log/slog"
	"net/http"

	"hot-coffee/internal/service"
)

// ReportHandler обрабатывает HTTP-запросы, связанные с отчетами.
type ReportHandler struct {
	service service.ReportService
	log     *slog.Logger
}

// NewReportHandler создает новый экземпляр хендлера отчетов.
func NewReportHandler(s service.ReportService, log *slog.Logger) *ReportHandler {
	return &ReportHandler{
		service: s,
		log:     log,
	}
}

// RegisterRoutes регистрирует все эндпоинты для отчетов в роутере.
func (h *ReportHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /reports/total-sales", h.GetTotalSales)
	mux.HandleFunc("GET /reports/popular-items", h.GetPopularItems)
}

// GetTotalSales обрабатывает запрос на получение общей выручки.
func (h *ReportHandler) GetTotalSales(w http.ResponseWriter, r *http.Request) {
	totalSales, err := h.service.GetTotalSales()
	if err != nil {
		h.log.Error("Failed to get total sales", "error", err)
		HandleError(w, err)
		return
	}
	// Оборачиваем float64 в map для корректного JSON ответа
	RespondWithJSON(w, http.StatusOK, map[string]float64{"total_sales": totalSales})
}

// GetPopularItems обрабатывает запрос на получение списка популярных товаров.
func (h *ReportHandler) GetPopularItems(w http.ResponseWriter, r *http.Request) {
	popularItems, err := h.service.GetPopularItems()
	if err != nil {
		h.log.Error("Failed to get popular items", "error", err)
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, popularItems)
}
