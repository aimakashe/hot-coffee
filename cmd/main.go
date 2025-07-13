package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"hot-coffee/internal/dal"
	"hot-coffee/internal/handler"
	"hot-coffee/internal/service"
	"hot-coffee/models"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

// --- Mock Inventory Repository ---
// Это временная заглушка, пока Разработчик 1 не закончит свою часть.
// Она считает, что любой запрошенный ингредиент существует.
type mockInventoryRepo struct{}

func (m *mockInventoryRepo) FindByID(id string) (*models.InventoryItem, error) {
	// Для целей валидации меню, нам достаточно вернуть не-nil указатель и nil ошибку.
	// В реальной реализации здесь будет поиск в inventory.json.
	if _, ok := mockInventoryData[id]; ok {
		item := mockInventoryData[id]
		return &item, nil
	}
	return nil, models.ErrInventoryItemNotFound
}

// Данные для заглушки, чтобы можно было проверить валидацию
var mockInventoryData = map[string]models.InventoryItem{
	"espresso_shot": {IngredientID: "espresso_shot", Name: "Espresso Shot", Quantity: 500, Unit: "shots"},
	"milk":          {IngredientID: "milk", Name: "Milk", Quantity: 10000, Unit: "ml"},
	"milk_foam":     {IngredientID: "milk_foam", Name: "Milk Foam", Quantity: 5000, Unit: "ml"},
	"hot_water":     {IngredientID: "hot_water", Name: "Hot Water", Quantity: 20000, Unit: "ml"},
	"flour":         {IngredientID: "flour", Name: "Flour", Quantity: 5000, Unit: "g"},
	"butter":        {IngredientID: "butter", Name: "Butter", Quantity: 2000, Unit: "g"},
}

// --- Конец Mock'а ---

// printUsage печатает информацию об использовании.
func printUsage() {
	fmt.Println("Coffee Shop Management System")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  hot-coffee [--port <N>] [--dir <S>]")
	fmt.Println("  hot-coffee --help")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  --help       Show this screen.")
	fmt.Println("  --port N     Port number. [default: 8080]")
	fmt.Println("  --dir S      Path to the data directory. [default: data]")
}

// setupLogger настраивает структурированный логгер.
func setupLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
}

// loggingMiddleware логирует все входящие HTTP-запросы.
func loggingMiddleware(next http.Handler, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Info("Request received",
			"method", r.Method,
			"path", r.URL.Path,
			"remote_addr", r.RemoteAddr,
		)
		next.ServeHTTP(w, r)
		log.Info("Request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"duration", time.Since(start),
		)
	})
}

func main() {
	// --- Парсинг флагов ---
	port := flag.Int("port", 8080, "Port to listen on")
	dataDir := flag.String("dir", "data", "Directory for data files")
	help := flag.Bool("help", false, "Show help message")
	flag.Parse()

	if *help {
		printUsage()
		os.Exit(0)
	}

	// --- Настройка ---
	log := setupLogger()

	// Проверяем, что директория data существует
	if _, err := os.Stat(*dataDir); os.IsNotExist(err) {
		log.Error("Data directory not found", "path", *dataDir)
		os.Exit(1)
	}

	// --- Инициализация зависимостей (Dependency Injection) ---
	log.Info("Initializing dependencies...")

	// 1. Создаем пути к файлам данных
	menuDataPath := filepath.Join(*dataDir, "menu_items.json")
	// inventoryDataPath := filepath.Join(*dataDir, "inventory.json") // Будет использоваться позже
	// ordersDataPath := filepath.Join(*dataDir, "orders.json") // Будет использоваться позже

	// 2. Создаем репозитории
	menuRepo := dal.NewJSONMenuRepository(menuDataPath)
	inventoryRepo := &mockInventoryRepo{} // Используем нашу заглушку!

	// 3. Создаем сервисы
	menuService := service.NewMenuService(menuRepo, inventoryRepo)

	// 4. Создаем хендлеры
	menuHandler := handler.NewMenuHandler(menuService, log)

	// --- Настройка роутера и сервера ---
	mux := http.NewServeMux()

	// Регистрируем роуты для меню
	menuHandler.RegisterRoutes(mux)
	log.Info("Menu routes registered")

	// Здесь будут регистрироваться другие хендлеры (orders, inventory, reports)

	// Оборачиваем роутер в middleware для логирования
	loggedMux := loggingMiddleware(mux, log)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", *port),
		Handler:      loggedMux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// --- Запуск сервера и Graceful Shutdown ---
	go func() {
		log.Info("Starting server", "address", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server shutdown failed", "error", err)
		os.Exit(1)
	}

	log.Info("Server gracefully stopped")
}
