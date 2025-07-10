# TODO-лист для разработки Coffee Shop Management System

## Разделение обязанностей

### Разработчик 1 (Backend Core + Orders)
**Ответственность:** Базовая архитектура, заказы, инвентарь

### Разработчик 2 (Menu + Reports)
**Ответственность:** Меню, отчеты, интеграция

---

## Общие задачи (делаем вместе)

### 1. Подготовка проекта
- [ ] Создать структуру проекта согласно layered architecture
- [ ] Настроить go.mod
- [ ] Создать базовые модели данных (`models/`)
- [ ] Создать директорию `data/` и первичные JSON файлы
- [ ] Настроить основной `main.go` с конфигурацией портов и директорий

---

## Разработчик 1: Backend Core + Orders + Inventory

### 2. Базовая архитектура и инфраструктура
- [ ] Создать базовые интерфейсы для всех слоев (repository, service, handler)
- [ ] Реализовать базовый HTTP сервер и роутинг
- [ ] Настроить logging с использованием `log/slog`
- [ ] Создать утилиты для работы с JSON файлами
- [ ] Реализовать обработку ошибок и HTTP статус кодов

### 3. Data Access Layer (Repository)
- [ ] Создать интерфейс `OrderRepository`
- [ ] Реализовать `OrderRepository` для работы с `orders.json`
- [ ] Создать интерфейс `InventoryRepository`
- [ ] Реализовать `InventoryRepository` для работы с `inventory.json`
- [ ] Добавить методы для атомарного обновления JSON файлов

### 4. Business Logic Layer - Orders
- [ ] Создать интерфейс `OrderService`
- [ ] Реализовать `OrderService` с методами:
  - [ ] CreateOrder (с проверкой инвентаря)
  - [ ] GetAllOrders
  - [ ] GetOrderByID
  - [ ] UpdateOrder
  - [ ] DeleteOrder
  - [ ] CloseOrder
- [ ] Реализовать логику проверки и списания инвентаря при создании заказа

### 5. Presentation Layer - Orders
- [ ] Создать `OrderHandler` с endpoints:
  - [ ] `POST /orders` - создание заказа
  - [ ] `GET /orders` - получение всех заказов
  - [ ] `GET /orders/{id}` - получение заказа по ID
  - [ ] `PUT /orders/{id}` - обновление заказа
  - [ ] `DELETE /orders/{id}` - удаление заказа
  - [ ] `POST /orders/{id}/close` - закрытие заказа

### 6. Business Logic Layer - Inventory
- [ ] Создать интерфейс `InventoryService`
- [ ] Реализовать `InventoryService` с методами:
  - [ ] GetAllInventoryItems
  - [ ] GetInventoryItemByID
  - [ ] AddInventoryItem
  - [ ] UpdateInventoryItem
  - [ ] DeleteInventoryItem
  - [ ] CheckAvailability (для проверки при заказе)
  - [ ] UpdateQuantity (для списания при заказе)

### 7. Presentation Layer - Inventory
- [ ] Создать `InventoryHandler` с endpoints:
  - [ ] `POST /inventory` - добавление товара в инвентарь
  - [ ] `GET /inventory` - получение всего инвентаря
  - [ ] `GET /inventory/{id}` - получение товара по ID
  - [ ] `PUT /inventory/{id}` - обновление товара
  - [ ] `DELETE /inventory/{id}` - удаление товара

---

## Разработчик 2: Menu + Reports + Integration

### 8. Data Access Layer - Menu
- [ ] Создать интерфейс `MenuRepository`
- [ ] Реализовать `MenuRepository` для работы с `menu_items.json`
- [ ] Добавить методы для работы с ингредиентами в меню

### 9. Business Logic Layer - Menu
- [ ] Создать интерфейс `MenuService`
- [ ] Реализовать `MenuService` с методами:
  - [ ] GetAllMenuItems
  - [ ] GetMenuItemByID
  - [ ] AddMenuItem
  - [ ] UpdateMenuItem
  - [ ] DeleteMenuItem
  - [ ] ValidateMenuItem (проверка корректности ингредиентов)

### 10. Presentation Layer - Menu
- [ ] Создать `MenuHandler` с endpoints:
  - [ ] `POST /menu` - добавление пункта меню
  - [ ] `GET /menu` - получение всего меню
  - [ ] `GET /menu/{id}` - получение пункта меню по ID
  - [ ] `PUT /menu/{id}` - обновление пункта меню
  - [ ] `DELETE /menu/{id}` - удаление пункта меню

### 11. Business Logic Layer - Reports/Aggregations
- [ ] Создать интерфейс `ReportService`
- [ ] Реализовать `ReportService` с методами:
  - [ ] GetTotalSales (подсчет общих продаж)
  - [ ] GetPopularItems (анализ популярных товаров)
  - [ ] GetOrdersAnalytics (дополнительная аналитика)

### 12. Presentation Layer - Reports
- [ ] Создать `ReportHandler` с endpoints:
  - [ ] `GET /reports/total-sales` - общие продажи
  - [ ] `GET /reports/popular-items` - популярные товары

### 13. Интеграция и финальная настройка
- [ ] Интегрировать все handlers в основной router
- [ ] Создать middleware для логирования запросов
- [ ] Добавить валидацию входных данных
- [ ] Реализовать graceful shutdown сервера
- [ ] Добавить обработку command-line аргументов (--help, --port, --dir)

---

## Финальные задачи (делаем вместе)

### 14. Тестирование и отладка
- [ ] Протестировать все endpoints через Postman/curl
- [ ] Проверить корректность работы с JSON файлами
- [ ] Протестировать inventory deduction при создании заказов
- [ ] Проверить логирование и обработку ошибок
- [ ] Протестировать edge cases (недостаток инвентаря, несуществующие ID и т.д.)

### 15. Документация и финализация
- [ ] Создать примеры запросов для API
- [ ] Проверить соответствие требованиям gofumpt
- [ ] Протестировать компиляцию: `go build -o hot-coffee .`
- [ ] Проверить работу с command-line аргументами
- [ ] Финальная проверка архитектуры и кода

---

## Порядок выполнения

1. **День 1-2:** Общие задачи (пункт 1)
2. **День 3-4:** Разработчик 1 работает над пунктами 2-4, Разработчик 2 над пунктами 8-9
3. **День 5-6:** Разработчик 1 работает над пунктами 5-7, Разработчик 2 над пунктами 10-12
4. **День 7:** Разработчик 2 работает над пунктом 13 (интеграция)
5. **День 8:** Общие задачи (пункты 14-15)

## Коммуникация

- Регулярные синхронизации для обсуждения интерфейсов
- Shared models и интерфейсы обсуждаются совместно
- Общий Git workflow с feature branches
- Code review перед мержем в main

## Важные моменты

- **Разработчик 1** должен первым реализовать базовые интерфейсы и архитектуру
- **Разработчик 2** может начать с создания моделей меню и базовой логики
- Важно сначала договориться о структуре интерфейсов между слоями
- Все изменения в общих моделях обсуждаются совместно