package handler

import (
	"hot-coffee/internal/service"
)

// ReportHandler handles HTTP requests for reports.
type reportHandler struct {
	reportService service.ReportService
}

// NewReportHandler creates a new ReportHandler instance.
func NewReportHandler(s service.ReportService) ReportHandler {
	return &reportHandler{
		reportService: s,
	}
}

// TODO: Implement ReportHandler methods (GetTotalSales, GetPopularItems)
