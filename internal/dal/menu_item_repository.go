package dal

import (
	"sync"
)

// MenuItemRepositoryJSON implements MenuItemRepository interface for JSON file storage.
type MenuItemRepositoryJSON struct {
	filePath string
	mu       sync.RWMutex // Mutex for this specific repository
}

// NewMenuItemRepository creates a new MenuItemRepositoryJSON instance.
func NewMenuItemRepository(filePath string) *MenuItemRepositoryJSON {
	return &MenuItemRepositoryJSON{
		filePath: filePath,
	}
}

// ... (остальной код MenuItemRepositoryJSON)
