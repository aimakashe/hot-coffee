package handler

import (
	"log/slog"
	"net/http"

	"hot-coffee/internal/service"
)

type ReportHandler struct {
	service service.ReportService
	log     *slog.Logger
}

func NewReportHandler(s service.ReportService, log *slog.Logger) *ReportHandler {
	return &ReportHandler{
		service: s,
		log:     log,
	}
}

func (h *ReportHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /reports/total-sales", h.GetTotalSales)
	mux.HandleFunc("GET /reports/popular-items", h.GetPopularItems)
}

func (h *ReportHandler) GetTotalSales(w http.ResponseWriter, r *http.Request) {
	totalSales, err := h.service.GetTotalSales()
	if err != nil {
		h.log.Error("Failed to get total sales", "error", err)
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, map[string]float64{"total_sales": totalSales})
}

func (h *ReportHandler) GetPopularItems(w http.ResponseWriter, r *http.Request) {
	popularItems, err := h.service.GetPopularItems()
	if err != nil {
		h.log.Error("Failed to get popular items", "error", err)
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, popularItems)
}
