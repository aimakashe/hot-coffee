package dal

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log/slog"
	"os"
	"sync"
)

var (
	fileMutexes   = make(map[string]*sync.RWMutex)
	fileMutexesMu sync.Mutex
)

func getFileMutex(filePath string) *sync.RWMutex {
	fileMutexesMu.Lock()
	defer fileMutexesMu.Unlock()
	if _, exists := fileMutexes[filePath]; !exists {
		fileMutexes[filePath] = &sync.RWMutex{}
	}
	return fileMutexes[filePath]
}

func LoadFromJSONFile(filePath string, data interface{}) error {
	mu := getFileMutex(filePath)
	mu.RLock()
	defer mu.RUnlock()

	slog.Debug("Loading data from file", "filePath", filePath)
	jsonData, err := ioutil.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			slog.Warn("File does not exist, returning empty data", "filePath", filePath)
			return nil
		}
		slog.Error("Failed to read JSON file", "filePath", filePath, "error", err)
		return fmt.Errorf("failed to read JSON file: %w", err)
	}

	if len(jsonData) == 0 {
		slog.Info("JSON file is empty, returning empty data", "filePath", filePath)
		return nil
	}

	if err := json.Unmarshal(jsonData, data); err != nil {
		slog.Error("Failed to unmarshal JSON data", "filePath", filePath, "error", err)
		return fmt.Errorf("failed to unmarshal JSON data from %s: %w", filePath, err)
	}
	slog.Debug("Successfully loaded data from file", "filePath", filePath)
	return nil
}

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
