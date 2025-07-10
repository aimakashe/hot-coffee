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

	// Validate data directory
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

	// Check for required files
	requiredFiles := []string{"orders.json", "menu_items.json", "inventory.json"}
	for _, file := range requiredFiles {
		filePath := filepath.Join(dataDir, file)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return fmt.Errorf("required file %s not found in data directory", file)
		}
	}

	return nil
}

// setupLogger configures structured logging
func setupLogger() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)
}

// setupRoutes sets up HTTP routes
func setupRoutes(config *Config) *http.ServeMux {
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "healthy"}`))
	})

	// TODO: Add handlers for orders, menu, inventory, and reports
	// This will be implemented by developers in their respective tasks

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
