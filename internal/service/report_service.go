package service

import (
	"log/slog"
	"sort"

	"hot-coffee/internal/dal"
	"hot-coffee/models"
)

type reportService struct {
	orderRepo dal.OrderRepository
	menuRepo  dal.MenuRepository
	log       *slog.Logger
}

func NewReportService(orderRepo dal.OrderRepository, menuRepo dal.MenuRepository, log *slog.Logger) ReportService {
	return &reportService{
		orderRepo: orderRepo,
		menuRepo:  menuRepo,
		log:       log,
	}
}

func (s *reportService) GetTotalSales() (float64, error) {
	// ИСПРАВЛЕНО: было GetAllOrders
	orders, err := s.orderRepo.GetAll()
	if err != nil {
		return 0, err
	}
	priceCache := make(map[string]float64)
	var totalSales float64
	for _, order := range orders {
		if order.Status != models.OrderStatusClosed {
			continue
		}
		for _, item := range order.Items {
			price, ok := priceCache[item.ProductID]
			if !ok {
				// ИСПРАВЛЕНО: было GetMenuItemByID
				menuItem, err := s.menuRepo.GetByID(item.ProductID)
				if err != nil {
					s.log.Warn("Could not find menu item for sales calculation", "product_id", item.ProductID, "order_id", order.ID)
					continue
				}
				price = menuItem.Price
				priceCache[item.ProductID] = price
			}
			totalSales += price * float64(item.Quantity)
		}
	}
	return totalSales, nil
}

func (s *reportService) GetPopularItems() ([]models.PopularMenuItem, error) {
	// ИСПРАВЛЕНО: было GetAllOrders
	orders, err := s.orderRepo.GetAll()
	if err != nil {
		return nil, err
	}
	itemCounts := make(map[string]int)
	for _, order := range orders {
		for _, item := range order.Items {
			itemCounts[item.ProductID] += item.Quantity
		}
	}
	var popularItems []models.PopularMenuItem
	for productID, count := range itemCounts {
		// ИСПРАВЛЕНО: было GetMenuItemByID
		menuItem, err := s.menuRepo.GetByID(productID)
		if err != nil {
			s.log.Warn("Could not find menu item for popularity report", "product_id", productID)
			continue
		}
		popularItems = append(popularItems, models.PopularMenuItem{
			ID:         productID,
			Name:       menuItem.Name,
			SalesCount: count,
		})
	}
	sort.Slice(popularItems, func(i, j int) bool {
		return popularItems[i].SalesCount > popularItems[j].SalesCount
	})
	return popularItems, nil
}
