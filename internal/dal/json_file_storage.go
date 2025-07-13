package dal

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log/slog"
	"os"
	"sync"
)

// fileMutexes stores a mutex for each file to ensure safe concurrent access
var (
	fileMutexes   = make(map[string]*sync.RWMutex)
	fileMutexesMu sync.Mutex // Mutex to protect access to fileMutexes map
)

// getFileMutex retrieves or creates a mutex for a given file path
func getFileMutex(filePath string) *sync.RWMutex {
	fileMutexesMu.Lock()
	defer fileMutexesMu.Unlock()
	if _, exists := fileMutexes[filePath]; !exists {
		fileMutexes[filePath] = &sync.RWMutex{}
	}
	return fileMutexes[filePath]
}

// LoadFromJSONFile reads data from a JSON file into the provided interface.
// It uses a read-write mutex to ensure thread-safe read operations.
func LoadFromJSONFile(filePath string, data interface{}) error {
	mu := getFileMutex(filePath)
	mu.RLock()
	defer mu.RUnlock()

	slog.Debug("Loading data from file", "filePath", filePath)
	jsonData, err := ioutil.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			slog.Warn("File does not exist, returning empty data", "filePath", filePath)
			// If file doesn't exist, it means there's no data, so we can return an empty slice/map
			return nil
		}
		slog.Error("Failed to read JSON file", "filePath", filePath, "error", err)
		return fmt.Errorf("failed to read JSON file: %w", err)
	}

	if len(jsonData) == 0 {
		slog.Info("JSON file is empty, returning empty data", "filePath", filePath)
		return nil // File is empty, effectively no data
	}

	if err := json.Unmarshal(jsonData, data); err != nil {
		slog.Error("Failed to unmarshal JSON data", "filePath", filePath, "error", err)
		return fmt.Errorf("failed to unmarshal JSON data from %s: %w", filePath, err)
	}
	slog.Debug("Successfully loaded data from file", "filePath", filePath)
	return nil
}

// SaveToJSONFile writes data from the provided interface to a JSON file.
// It uses a read-write mutex to ensure thread-safe write operations.
func SaveToJSONFile(filePath string, data interface{}) error {
	mu := getFileMutex(filePath)
	mu.Lock()
	defer mu.Unlock()

	slog.Debug("Saving data to file", "filePath", filePath)
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		slog.Error("Failed to marshal JSON data", "error", err)
		return fmt.Errorf("failed to marshal data to JSON: %w", err)
	}

	// Use a temporary file to ensure atomicity
	tmpFilePath := filePath + ".tmp"
	if err := ioutil.WriteFile(tmpFilePath, jsonData, 0o644); err != nil {
		slog.Error("Failed to write temporary JSON file", "filePath", tmpFilePath, "error", err)
		return fmt.Errorf("failed to write temporary JSON file: %w", err)
	}

	if err := os.Rename(tmpFilePath, filePath); err != nil {
		slog.Error("Failed to rename temporary file", "from", tmpFilePath, "to", filePath, "error", err)
		return fmt.Errorf("failed to rename temporary file: %w", err)
	}
	slog.Debug("Successfully saved data to file", "filePath", filePath)
	return nil
}
