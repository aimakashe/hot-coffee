package service

import (
	"fmt"
	"hot-coffee/internal/dal"
	"hot-coffee/models"
)

// !!! ВРЕМЕННЫЙ ИНТЕРФЕЙС !!!
// Этот интерфейс нужен, чтобы наш MenuService мог компилироваться.
// Позже мы заменим его на реальный интерфейс от Разработчика 1.
type InventoryRepository interface {
	FindByID(id string) (*models.InventoryItem, error)
}

// MenuService определяет интерфейс для бизнес-логики, связанной с меню.
type MenuService interface {
	GetAllMenuItems() ([]models.MenuItem, error)
	GetMenuItemByID(id string) (*models.MenuItem, error)
	AddMenuItem(menuItem models.MenuItem) error
	UpdateMenuItem(menuItem models.MenuItem) error
	DeleteMenuItem(id string) error
}

// menuService - это реализация MenuService.
type menuService struct {
	menuRepo      dal.MenuRepository
	inventoryRepo InventoryRepository // Используем наш временный интерфейс
}

// NewMenuService создает новый экземпляр сервиса меню.
func NewMenuService(menuRepo dal.MenuRepository, inventoryRepo InventoryRepository) MenuService {
	return &menuService{
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

// validateMenuItem проверяет, что пункт меню корректен.
// Главная проверка: существуют ли все ингредиенты в инвентаре.
func (s *menuService) validateMenuItem(item *models.MenuItem) error {
	if item.Name == "" {
		return fmt.Errorf("menu item name cannot be empty")
	}
	if item.Price <= 0 {
		return fmt.Errorf("menu item price must be positive")
	}
	if len(item.Ingredients) == 0 {
		return fmt.Errorf("menu item must have at least one ingredient")
	}

	// Проверяем каждый ингредиент на наличие в инвентаре
	for _, ingredient := range item.Ingredients {
		_, err := s.inventoryRepo.FindByID(ingredient.IngredientID)
		if err != nil {
			// Если репозиторий инвентаря вернул ошибку (например, не найдено),
			// то и наш пункт меню невалиден.
			return fmt.Errorf("ingredient with id '%s' not found in inventory", ingredient.IngredientID)
		}
	}
	return nil
}

// GetAllMenuItems просто передает вызов репозиторию.
func (s *menuService) GetAllMenuItems() ([]models.MenuItem, error) {
	return s.menuRepo.FindAll()
}

// GetMenuItemByID просто передает вызов репозиторию.
func (s *menuService) GetMenuItemByID(id string) (*models.MenuItem, error) {
	return s.menuRepo.FindByID(id)
}

// AddMenuItem сначала валидирует, а затем сохраняет новый пункт меню.
func (s *menuService) AddMenuItem(menuItem models.MenuItem) error {
	// Сначала валидация
	if err := s.validateMenuItem(&menuItem); err != nil {
		return err
	}
	// Затем сохранение
	return s.menuRepo.Save(menuItem)
}

// UpdateMenuItem валидирует и обновляет существующий пункт меню.
func (s *menuService) UpdateMenuItem(menuItem models.MenuItem) error {
	// Убедимся, что такой элемент вообще существует перед обновлением
	_, err := s.menuRepo.FindByID(menuItem.ID)
	if err != nil {
		return err // Возвращаем ошибку, если не найдено
	}

	// Валидируем измененные данные
	if err := s.validateMenuItem(&menuItem); err != nil {
		return err
	}

	// Обновляем
	return s.menuRepo.Update(menuItem)
}

// DeleteMenuItem просто передает вызов репозиторию.
func (s *menuService) DeleteMenuItem(id string) error {
	return s.menuRepo.Delete(id)
}
