package service

import (
	"hot-coffee/internal/dal"
)

// ReportService manages reporting and aggregation logic.
type reportService struct {
	orderRepo dal.OrderRepository
	menuRepo  dal.MenuItemRepository
}

// NewReportService creates a new ReportService instance.
func NewReportService(orderRepo dal.OrderRepository, menuRepo dal.MenuItemRepository) ReportService {
	return &reportService{
		orderRepo: orderRepo,
		menuRepo:  menuRepo,
	}
}

// TODO: Implement ReportService methods (GetTotalSales, GetPopularItems)
