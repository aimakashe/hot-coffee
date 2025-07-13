package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"hot-coffee/internal/dal"
	"hot-coffee/internal/handler"
	"hot-coffee/internal/service"
)

func main() {
	// 1. Настройка логгера
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	// 2. Парсинг флагов
	port := flag.Int("port", 8080, "Port to listen on")
	dataDir := flag.String("dir", "data", "Directory for data files")
	help := flag.Bool("help", false, "Show help message")
	flag.Parse()

	if *help {
		fmt.Println("Usage: hot-coffee [--port <N>] [--dir <S>]")
		flag.PrintDefaults()
		os.Exit(0)
	}

	// 3. Инициализация зависимостей
	log := slog.Default()
	log.Info("Initializing application...")

	// Пути к файлам данных
	ordersPath := filepath.Join(*dataDir, "orders.json")
	menuPath := filepath.Join(*dataDir, "menu_items.json")
	inventoryPath := filepath.Join(*dataDir, "inventory.json")

	// --- Слой DAL (Repositories) ---
	orderRepo := dal.NewOrderRepository(ordersPath)
	menuRepo := dal.NewMenuRepository(menuPath)
	inventoryRepo := dal.NewInventoryRepository(inventoryPath)

	// --- Слой Service (Бизнес-логика) ---
	orderService := service.NewOrderService(orderRepo, menuRepo, inventoryRepo)
	inventoryService := service.NewInventoryService(inventoryRepo)
	menuService := service.NewMenuService(menuRepo, inventoryRepo)
	reportService := service.NewReportService(orderRepo, menuRepo, log)

	// --- Слой Handler (Представление) ---
	orderHandler := handler.NewOrderHandler(orderService)
	inventoryHandler := handler.NewInventoryHandler(inventoryService)
	menuHandler := handler.NewMenuHandler(menuService, log)
	reportHandler := handler.NewReportHandler(reportService, log)

	// 4. Настройка роутера
	mux := http.NewServeMux()

	// Регистрация всех маршрутов
	orderHandler.RegisterRoutes(mux)
	inventoryHandler.RegisterRoutes(mux)
	menuHandler.RegisterRoutes(mux)
	reportHandler.RegisterRoutes(mux)
	log.Info("All routes registered")

	// 5. Запуск сервера с Graceful Shutdown
	server := &http.Server{
		Addr:         ":" + strconv.Itoa(*port),
		Handler:      handler.LoggingMiddleware(mux, log),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("Server is starting", "address", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error("Server shutdown failed", "error", err)
		os.Exit(1)
	}
	log.Info("Server stopped gracefully")
}
