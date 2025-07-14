# Hot Coffee - Coffee Shop Management System

A lightweight backend system for managing a coffee shop's orders, menu, and inventory, built with Go. This project serves as a practical example of a RESTful API using a layered architecture.

## About The Project
This project simulates the backend of a coffee shop's management system. It allows staff to manage orders, oversee ingredient stock levels, and update the menu via a clean RESTful API. Instead of a traditional database, all data is persisted locally in JSON files.

The application is built with a focus on clean code, maintainability, and standard Go practices, including structured logging and graceful shutdown.

### Key Features

* **Full CRUD Operations** for Orders, Menu Items, and Inventory.

* **Automatic Inventory Deduction** upon successful order creation.

* **Aggregate Reporting** for total sales (from closed orders) and most popular items.

* **Layered Architecture** (Handler, Service, Repository) for clear separation of concerns.

* **Structured Logging** using Go's standard log/slog package.

* **"Close Shift" Functionality** to clear daily orders and finalize a work period.

* **Configurable** port and data directory via command-line flags.

## Architecture

The application follows a classic three-layered architecture:

* **Handler Layer** (`/internal/handler`): Responsible for handling HTTP requests, parsing incoming data, validating input, and sending JSON responses. It's the entry point for all API interactions.

* **Service Layer** (`/internal/service`): Contains the core business logic. It orchestrates operations between different data models (e.g., deducting inventory when an order is created) and is responsible for data processing and validation.

* **Repository Layer** (`/internal/repository`): The data access layer. It is responsible for all communication with the data source, which in this case involves reading from and writing to JSON files. This layer abstracts the data storage mechanism from the rest of the application.

## Getting Started
Follow these instructions to get a local copy up and running.

### Prerequisites
* Go (version 1.22 or newer is recommended).

### Installation & Running
1. **Clone the repository:**

```bash
git clone https://github.com/your_username/hot-coffee.git
cd hot-coffee
```

2. **Build the application:**

From the root directory, run the build command. This will create an executable file named `hot-coffee`.

```bash
go build -o hot-coffee ./cmd
```

3. **Run the server:**

```bash
./hot-coffee
```

By default, the server will start on port `8080` and use the `./data` directory for JSON files.

### Command-Line Flags
You can configure the server with the following flags:

* `--port <number>`: Sets the port number for the server (e.g., `--port 8081`).

* `--dir <path>`: Sets the path to the data directory (e.g., `--dir /path/to/your/data`).

* `--help`: Shows the usage information.

Example:

```bash
./hot-coffee --port 8081
```

## API Endpoints
Here is a list of all available API endpoints.

### Orders

|Method  |Endpoint            |Description                             |
|--------|--------------------|----------------------------------------|
|`POST`  |`/orders`           |Create a new order                      |
|`GET`   |`/orders`           |Retrieve all orders.                    |
|`GET`   |`/orders/{id}`      |Retrieve a specific order by its ID.    |
|`PUT`   |`/orders/{id}`      |Update an existing order (only if open).|
|`DELETE`|`/orders/{id}`      |Delete an order (only if open).         |
|`POST`  |`/orders/{id}/close`|Close an order, marking it as a sale.   |

### Menu Items

|Method  |Endpoint    |Description                         |
|--------|------------|------------------------------------|
|`POST`  |`/menu`     |Add a new item to the menu.         |
|`GET`   |`/menu`     |Retrieve all menu items.            |
|`GET`   |`/menu/{id}`|Retrieve a specific menu item by ID.|
|`PUT`   |`/menu/{id}`|Update a menu item.                 |
|`DELETE`|`/menu/{id}`|Delete a menu item.                 |

### Inventory

|Method  |Endpoint         |Description                              |
|--------|-----------------|-----------------------------------------|
|`POST`  |`/inventory`     |Add a new ingredient to the inventory.   |
|`GET`   |`/inventory`     |Retrieve all inventory items.            |
|`GET`   |`/inventory/{id}`|Retrieve a specific ingredient by ID.    |
|`PUT`   |`/inventory/{id}`|Update an inventory item (e.g., restock).|
|`DELETE`|`/inventory/{id}`|Delete an inventory item.                |

### Reports & Aggregations

|Method|Endpoint                |Description                                    |
|------|------------------------|-----------------------------------------------|
|`GET` |`/reports/total-sales`  |`Get the total sales amount from closed orders.|
|`GET` |`/reports/popular-items`|Get a list of menu items sorted by sales count.|
|`POST`|`/reports/shift/close`  |Close the shift, clearing all current orders.  |

## Example Usage

### Create a new order

```bash
curl -i -X POST -H "Content-Type: application/json" \
-d '{
  "customer_name": "Jane Doe",
  "items": [
    {
      "product_id": "cappuccino",
      "quantity": 1
    },
    {
      "product_id": "croissant",
      "quantity": 2
    }
  ]
}' http://localhost:8080/orders
```

### Close the daily shift

This action will archive the day's business by clearing all entries from `orders.json`.

```bash
curl -i -X POST http://localhost:8080/reports/shift/close
```

### Expected Response:

```JSON
{
    "message": "Shift closed successfully, all orders have been cleared."
}
```
## Alem students: aimakashe ![Captain](crown.svg) and altazhmag
