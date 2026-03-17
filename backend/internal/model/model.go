package model

import "time"

type Inventory struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	SKU           string    `json:"sku"`
	Customer      string    `json:"customer"`
	PhysicalStock int       `json:"physical_stock"`
	ReservedStock int       `json:"reserved_stock"`
	AvailableStock int      `json:"available_stock"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type StockIn struct {
	ID          string    `json:"id"`
	InventoryID string    `json:"inventory_id"`
	Quantity    int       `json:"quantity"`
	Status      string    `json:"status"`
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	// Joined fields
	ItemName string `json:"item_name,omitempty"`
	ItemSKU  string `json:"item_sku,omitempty"`
}

type StockOut struct {
	ID          string    `json:"id"`
	InventoryID string    `json:"inventory_id"`
	Quantity    int       `json:"quantity"`
	Status      string    `json:"status"`
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	// Joined fields
	ItemName string `json:"item_name,omitempty"`
	ItemSKU  string `json:"item_sku,omitempty"`
}

type StockLog struct {
	ID         string    `json:"id"`
	RefID      string    `json:"ref_id"`
	FromStatus string    `json:"from_status"`
	ToStatus   string    `json:"to_status"`
	Notes      string    `json:"notes"`
	CreatedAt  time.Time `json:"created_at"`
}

type TransactionReport struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	InventoryID string    `json:"inventory_id"`
	ItemName    string    `json:"item_name"`
	ItemSKU     string    `json:"item_sku"`
	Quantity    int       `json:"quantity"`
	Status      string    `json:"status"`
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Logs        []StockLog `json:"logs,omitempty"`
}

// Request DTOs
type CreateInventoryRequest struct {
	Name     string `json:"name" binding:"required"`
	SKU      string `json:"sku" binding:"required"`
	Customer string `json:"customer"`
}

type UpdateInventoryRequest struct {
	Name     string `json:"name"`
	SKU      string `json:"sku"`
	Customer string `json:"customer"`
}

type AdjustStockRequest struct {
	Quantity int    `json:"quantity" binding:"required"`
	Reason   string `json:"reason"`
}

type CreateStockInRequest struct {
	InventoryID string `json:"inventory_id" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,min=1"`
	Notes       string `json:"notes"`
}

type CreateStockOutRequest struct {
	InventoryID string `json:"inventory_id" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,min=1"`
	Notes       string `json:"notes"`
}

type StatusUpdateRequest struct {
	Notes string `json:"notes"`
}

// Response wrapper
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Filter
type InventoryFilter struct {
	Name     string `form:"name"`
	SKU      string `form:"sku"`
	Customer string `form:"customer"`
}
