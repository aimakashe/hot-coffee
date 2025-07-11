package main

import (
	"context"
	"encoding/json"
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

	"hot-coffee/internal/dal"     // New import for DAL
	"hot-coffee/internal/handler" // New import for Handlers
	"hot-coffee/internal/service" // New import for Services
	"hot-coffee/models"           // New import for Models (for initial file check)
)

// Config holds application configuration
type Config struct {
	Port    int
	DataDir string
}

// parseFlags parses command line arguments
func parseFlags() (*Config, error) {
	var (
		port    = flag.Int("port", 8080, "Port number")
		dataDir = flag.String("dir", "data", "Path to the data directory")
		help    = flag.Bool("help", false, "Show help")
	)

	flag.Parse()

	if *help {
		printUsage()
		os.Exit(0)
	}

	// Validate port
	if *port < 1 || *port > 65535 {
		return nil, fmt.Errorf("invalid port number: %d", *port)
	}

	// Validate data directory and ensure required files
	if err := ensureDataDir(*dataDir); err != nil {
		return nil, fmt.Errorf("data directory error: %w", err)
	}

	return &Config{
		Port:    *port,
		DataDir: *dataDir,
	}, nil
}

// printUsage prints usage information
func printUsage() {
	fmt.Println("Coffee Shop Management System")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  hot-coffee [--port <N>] [--dir <S>]")
	fmt.Println("  hot-coffee --help")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  --help       Show this screen.")
	fmt.Println("  --port N     Port number.")
	fmt.Println("  --dir S      Path to the data directory.")
}

// ensureDataDir ensures the data directory exists and contains required files
func ensureDataDir(dataDir string) error {
	// Create directory if it doesn't exist
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	// Check for required files and create them if they don't exist and are empty JSON arrays
	requiredFiles := map[string]interface{}{
		"orders.json":     []models.Order{},
		"menu_items.json": []models.MenuItem{},
		"inventory.json":  []models.InventoryItem{},
	}

	for fileName, initialContent := range requiredFiles {
		filePath := filepath.Join(dataDir, fileName)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			slog.Info("Creating initial empty JSON file", "filePath", filePath)
			jsonData, err := json.MarshalIndent(initialContent, "", "  ") // Use json package here
			if err != nil {
				return fmt.Errorf("failed to marshal initial content for %s: %w", fileName, err)
			}
			if err := os.WriteFile(filePath, jsonData, 0644); err != nil {
				return fmt.Errorf("failed to create initial %s: %w", fileName, err)
			}
		} else if err != nil {
			return fmt.Errorf("error checking file %s: %w", filePath, err)
		}
	}
	return nil
}

// setupLogger configures structured logging
func setupLogger() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug, // Set to Debug for more detailed logs during development
	}))
	slog.SetDefault(logger)
}

// setupRoutes sets up HTTP routes and initializes layers
func setupRoutes(config *Config) *http.ServeMux {
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "healthy"}`))
	})

	// Initialize Data Access Layer (Repositories)
	orderRepo := dal.NewOrderRepository(filepath.Join(config.DataDir, "orders.json"))
	menuItemRepo := dal.NewMenuItemRepository(filepath.Join(config.DataDir, "menu_items.json"))
	inventoryRepo := dal.NewInventoryRepository(filepath.Join(config.DataDir, "inventory.json"))

	// Initialize Business Logic Layer (Services)
	// Pass repositories to services
	orderService := service.NewOrderService(orderRepo, menuItemRepo, inventoryRepo)
	menuItemService := service.NewMenuItemService(menuItemRepo)
	inventoryService := service.NewInventoryService(inventoryRepo)
	reportService := service.NewReportService(orderRepo, menuItemRepo)

	// Initialize Presentation Layer (Handlers)
	// Pass services to handlers
	orderHandler := handler.NewOrderHandler(orderService)
	menuItemHandler := handler.NewMenuItemHandler(menuItemService)
	inventoryHandler := handler.NewInventoryHandler(inventoryService)
	reportHandler := handler.NewReportHandler(reportService)

	// Register Handlers' routes
	// Orders
	mux.HandleFunc("POST /orders", orderHandler.CreateOrder)
	mux.HandleFunc("GET /orders", orderHandler.GetAllOrders)
	mux.HandleFunc("GET /orders/{id}", orderHandler.GetOrderByID)
	mux.HandleFunc("PUT /orders/{id}", orderHandler.UpdateOrder)
	mux.HandleFunc("DELETE /orders/{id}", orderHandler.DeleteOrder)
	mux.HandleFunc("POST /orders/{id}/close", orderHandler.CloseOrder)

	// Menu Items
	mux.HandleFunc("POST /menu", menuItemHandler.AddMenuItem)
	mux.HandleFunc("GET /menu", menuItemHandler.GetAllMenuItems)
	mux.HandleFunc("GET /menu/{id}", menuItemHandler.GetMenuItemByID)
	mux.HandleFunc("PUT /menu/{id}", menuItemHandler.UpdateMenuItem)
	mux.HandleFunc("DELETE /menu/{id}", menuItemHandler.DeleteMenuItem)

	// Inventory
	mux.HandleFunc("POST /inventory", inventoryHandler.AddInventoryItem)
	mux.HandleFunc("GET /inventory", inventoryHandler.GetAllInventoryItems)
	mux.HandleFunc("GET /inventory/{id}", inventoryHandler.GetInventoryItemByID)
	mux.HandleFunc("PUT /inventory/{id}", inventoryHandler.UpdateInventoryItem)
	mux.HandleFunc("DELETE /inventory/{id}", inventoryHandler.DeleteInventoryItem)

	// Reports
	mux.HandleFunc("GET /reports/total-sales", reportHandler.GetTotalSales)
	mux.HandleFunc("GET /reports/popular-items", reportHandler.GetPopularItems)

	return mux
}

// loggingMiddleware logs HTTP requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Call the next handler
		next.ServeHTTP(w, r)

		// Log the request
		slog.Info("HTTP Request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration", time.Since(start),
			"remote_addr", r.RemoteAddr,
			"user_agent", r.UserAgent(), // Added user agent for more context
		)
	})
}

func main() {
	// Setup logging
	setupLogger()

	// Parse command line arguments
	config, err := parseFlags()
	if err != nil {
		slog.Error("Configuration error", "error", err)
		os.Exit(1)
	}

	slog.Info("Starting Coffee Shop Management System",
		"port", config.Port,
		"data_dir", config.DataDir,
	)

	// Setup routes
	mux := setupRoutes(config)

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + strconv.Itoa(config.Port),
		Handler:      loggingMiddleware(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		slog.Info("Server starting", "address", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down server...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("Server exited successfully")
}
