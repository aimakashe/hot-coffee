package handler

import (
	"log/slog"
	"net/http"

	"hot-coffee/internal/service"
)

type ReportHandler struct {
	reportService service.ReportService
	log           *slog.Logger
}

func NewReportHandler(s service.ReportService, log *slog.Logger) *ReportHandler {
	return &ReportHandler{
		reportService: s,
		log:           log,
	}
}

func (h *ReportHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /reports/total-sales", h.GetTotalSales)
	mux.HandleFunc("GET /reports/popular-items", h.GetPopularItems)
	mux.HandleFunc("POST /reports/shift/close", h.CloseShift)
}

func (h *ReportHandler) GetTotalSales(w http.ResponseWriter, r *http.Request) {
	totalSales, err := h.reportService.GetTotalSales()
	if err != nil {
		h.log.Error("Failed to get total sales", "error", err)
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, map[string]float64{"total_sales": totalSales})
}

func (h *ReportHandler) GetPopularItems(w http.ResponseWriter, r *http.Request) {
	popularItems, err := h.reportService.GetPopularItems()
	if err != nil {
		h.log.Error("Failed to get popular items", "error", err)
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, popularItems)
}

func (h *ReportHandler) CloseShift(w http.ResponseWriter, r *http.Request) {
	if err := h.reportService.CloseShift(); err != nil {
		HandleError(w, err)
		return
	}
	RespondWithJSON(w, http.StatusOK, map[string]string{"message": "Shift closed successfully, all orders have been cleared."})
}
