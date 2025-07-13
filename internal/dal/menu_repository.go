package dal

import (
	"encoding/json"
	"hot-coffee/models"
	"os"
	"sync"
)

// MenuRepository определяет интерфейс для работы с хранилищем пунктов меню.
type MenuRepository interface {
	FindAll() ([]models.MenuItem, error)
	FindByID(id string) (*models.MenuItem, error)
	Save(menuItem models.MenuItem) error
	Update(menuItem models.MenuItem) error
	Delete(id string) error
}

// jsonMenuRepository - это реализация MenuRepository для работы с JSON файлом.
type jsonMenuRepository struct {
	filePath string
	mu       sync.RWMutex // RWMutex для безопасного доступа к файлу
}

// NewJSONMenuRepository создает новый экземпляр репозитория меню.
func NewJSONMenuRepository(filePath string) MenuRepository {
	return &jsonMenuRepository{
		filePath: filePath,
	}
}

// readItems читает и декодирует все пункты меню из JSON файла.
func (r *jsonMenuRepository) readItems() ([]models.MenuItem, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		// Если файл не существует, возвращаем пустой срез
		if os.IsNotExist(err) {
			return []models.MenuItem{}, nil
		}
		return nil, err
	}

	if len(data) == 0 {
		return []models.MenuItem{}, nil
	}

	var items []models.MenuItem
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// writeItems кодирует и записывает все пункты меню в JSON файл.
func (r *jsonMenuRepository) writeItems(items []models.MenuItem) error {
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

// FindAll возвращает все пункты меню.
func (r *jsonMenuRepository) FindAll() ([]models.MenuItem, error) {
	r.mu.RLock() // Блокировка на чтение
	defer r.mu.RUnlock()
	return r.readItems()
}

// FindByID находит пункт меню по его ID.
func (r *jsonMenuRepository) FindByID(id string) (*models.MenuItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items, err := r.readItems()
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		if item.ID == id {
			return &item, nil
		}
	}

	return nil, models.ErrMenuItemNotFound
}

// Save добавляет новый пункт меню в хранилище.
func (r *jsonMenuRepository) Save(menuItem models.MenuItem) error {
	r.mu.Lock() // Полная блокировка на запись
	defer r.mu.Unlock()

	items, err := r.readItems()
	if err != nil {
		return err
	}

	// Проверяем, существует ли уже товар с таким ID
	for _, item := range items {
		if item.ID == menuItem.ID {
			return models.ErrInvalidInput // или можно создать специальную ошибку "item already exists"
		}
	}

	items = append(items, menuItem)
	return r.writeItems(items)
}

// Update обновляет существующий пункт меню.
func (r *jsonMenuRepository) Update(menuItem models.MenuItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	items, err := r.readItems()
	if err != nil {
		return err
	}

	found := false
	for i, item := range items {
		if item.ID == menuItem.ID {
			items[i] = menuItem
			found = true
			break
		}
	}

	if !found {
		return models.ErrMenuItemNotFound
	}

	return r.writeItems(items)
}

// Delete удаляет пункт меню по ID.
func (r *jsonMenuRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	items, err := r.readItems()
	if err != nil {
		return err
	}

	var newItems []models.MenuItem
	found := false
	for _, item := range items {
		if item.ID == id {
			found = true
			continue // Пропускаем элемент, который нужно удалить
		}
		newItems = append(newItems, item)
	}

	if !found {
		return models.ErrMenuItemNotFound
	}

	return r.writeItems(newItems)
}
