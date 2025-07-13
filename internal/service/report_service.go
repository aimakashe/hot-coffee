package service

import (
	"hot-coffee/internal/dal"
	"hot-coffee/models"
	"log/slog"
	"sort"
	"time"
)

// !!! ВРЕМЕННЫЙ ИНТЕРФЕЙС и MOCK !!!
// Это заглушки для OrderRepository, пока Разработчик 1 не закончит свою часть.
type OrderRepository interface {
	FindAll() ([]models.Order, error)
}

type mockOrderRepo struct{}

func (m *mockOrderRepo) FindAll() ([]models.Order, error) {
	// Возвращаем несколько примеров заказов для тестирования отчетов
	return []models.Order{
		{
			ID:           "order1",
			CustomerName: "John Doe",
			Items: []models.OrderItem{
				{ProductID: "latte", Quantity: 2},     // 2 * 3.50 = 7.00
				{ProductID: "croissant", Quantity: 1}, // 1 * 2.00 = 2.00
			},
			Status:    models.OrderStatusClosed, // Закрытый заказ, учитывается в продажах
			CreatedAt: time.Now().String(),
		},
		{
			ID:           "order2",
			CustomerName: "Jane Smith",
			Items: []models.OrderItem{
				{ProductID: "espresso", Quantity: 1}, // 1 * 2.50 = 2.50
			},
			Status:    models.OrderStatusClosed,
			CreatedAt: time.Now().String(),
		},
		{
			ID:           "order3",
			CustomerName: "Mike Ross",
			Items: []models.OrderItem{
				{ProductID: "latte", Quantity: 1}, // 1 * 3.50 = 3.50
			},
			Status:    models.OrderStatusOpen, // Открытый заказ, НЕ учитывается в продажах
			CreatedAt: time.Now().String(),
		},
	}, nil
}

// --- Конец Mock'а ---

// TotalSalesResponse структура для ответа по общим продажам.
type TotalSalesResponse struct {
	TotalSales float64 `json:"total_sales"`
}

// PopularItemResponse структура для ответа по популярным товарам.
type PopularItemResponse struct {
	ProductID string `json:"product_id"`
	Name      string `json:"name"`
	Count     int    `json:"count"`
}

// ReportService определяет интерфейс для бизнес-логики отчетов.
type ReportService interface {
	GetTotalSales() (*TotalSalesResponse, error)
	GetPopularItems() ([]PopularItemResponse, error)
}

// reportService реализация ReportService.
type reportService struct {
	orderRepo OrderRepository
	menuRepo  dal.MenuRepository
	log       *slog.Logger
}

// NewReportService создает новый экземпляр сервиса отчетов.
func NewReportService(orderRepo OrderRepository, menuRepo dal.MenuRepository, log *slog.Logger) ReportService {
	return &reportService{
		orderRepo: orderRepo,
		menuRepo:  menuRepo,
		log:       log,
	}
}

// GetTotalSales вычисляет общую сумму продаж по всем закрытым заказам.
func (s *reportService) GetTotalSales() (*TotalSalesResponse, error) {
	orders, err := s.orderRepo.FindAll()
	if err != nil {
		return nil, err
	}

	// Кэшируем цены, чтобы не обращаться к репозиторию меню в цикле много раз
	priceCache := make(map[string]float64)
	var totalSales float64

	for _, order := range orders {
		// Учитываем только закрытые заказы
		if order.Status != models.OrderStatusClosed {
			continue
		}

		for _, item := range order.Items {
			price, ok := priceCache[item.ProductID]
			if !ok {
				// Если цены нет в кэше, получаем ее из репозитория меню
				menuItem, err := s.menuRepo.FindByID(item.ProductID)
				if err != nil {
					s.log.Warn("Could not find menu item for sales calculation", "product_id", item.ProductID, "order_id", order.ID)
					continue // Пропускаем товар, если он не найден в меню
				}
				price = menuItem.Price
				priceCache[item.ProductID] = price
			}
			totalSales += price * float64(item.Quantity)
		}
	}

	return &TotalSalesResponse{TotalSales: totalSales}, nil
}

// GetPopularItems анализирует все заказы и возвращает список самых популярных товаров.
func (s *reportService) GetPopularItems() ([]PopularItemResponse, error) {
	orders, err := s.orderRepo.FindAll()
	if err != nil {
		return nil, err
	}

	// Считаем количество каждого проданного товара
	itemCounts := make(map[string]int)
	for _, order := range orders {
		for _, item := range order.Items {
			itemCounts[item.ProductID] += item.Quantity
		}
	}

	var popularItems []PopularItemResponse
	for productID, count := range itemCounts {
		menuItem, err := s.menuRepo.FindByID(productID)
		if err != nil {
			s.log.Warn("Could not find menu item for popularity report", "product_id", productID)
			continue // Пропускаем, если товар удален из меню
		}
		popularItems = append(popularItems, PopularItemResponse{
			ProductID: productID,
			Name:      menuItem.Name,
			Count:     count,
		})
	}

	// Сортируем товары по популярности (от большего к меньшему)
	sort.Slice(popularItems, func(i, j int) bool {
		return popularItems[i].Count > popularItems[j].Count
	})

	return popularItems, nil
}
