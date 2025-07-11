package dal

import (
	"sync"
)

// InventoryRepositoryJSON implements InventoryRepository interface for JSON file storage.
type InventoryRepositoryJSON struct {
	filePath string
	mu       sync.RWMutex // Mutex for this specific repository
}

// NewInventoryRepository creates a new InventoryRepositoryJSON instance.
func NewInventoryRepository(filePath string) *InventoryRepositoryJSON {
	return &InventoryRepositoryJSON{
		filePath: filePath,
	}
}

// ... (остальной код InventoryRepositoryJSON)
