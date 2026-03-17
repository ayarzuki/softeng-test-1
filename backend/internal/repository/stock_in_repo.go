package repository

import (
	"database/sql"

	"smart-inventory/internal/model"
)

type StockInRepository struct {
	db *sql.DB
}

func NewStockInRepository(db *sql.DB) *StockInRepository {
	return &StockInRepository{db: db}
}

func (r *StockInRepository) List() ([]model.StockIn, error) {
	query := `SELECT si.id, si.inventory_id, si.quantity, si.status, si.notes, si.created_at, si.updated_at,
			  i.name, i.sku
			  FROM stock_in si JOIN inventory i ON si.inventory_id = i.id
			  ORDER BY si.created_at DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.StockIn
	for rows.Next() {
		var item model.StockIn
		if err := rows.Scan(&item.ID, &item.InventoryID, &item.Quantity, &item.Status,
			&item.Notes, &item.CreatedAt, &item.UpdatedAt, &item.ItemName, &item.ItemSKU); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *StockInRepository) GetByID(id string) (*model.StockIn, error) {
	query := `SELECT si.id, si.inventory_id, si.quantity, si.status, si.notes, si.created_at, si.updated_at,
			  i.name, i.sku
			  FROM stock_in si JOIN inventory i ON si.inventory_id = i.id WHERE si.id = $1`
	var item model.StockIn
	err := r.db.QueryRow(query, id).Scan(&item.ID, &item.InventoryID, &item.Quantity, &item.Status,
		&item.Notes, &item.CreatedAt, &item.UpdatedAt, &item.ItemName, &item.ItemSKU)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *StockInRepository) GetByIDTx(tx *sql.Tx, id string) (*model.StockIn, error) {
	query := `SELECT si.id, si.inventory_id, si.quantity, si.status, si.notes, si.created_at, si.updated_at,
			  i.name, i.sku
			  FROM stock_in si JOIN inventory i ON si.inventory_id = i.id WHERE si.id = $1 FOR UPDATE OF si`
	var item model.StockIn
	err := tx.QueryRow(query, id).Scan(&item.ID, &item.InventoryID, &item.Quantity, &item.Status,
		&item.Notes, &item.CreatedAt, &item.UpdatedAt, &item.ItemName, &item.ItemSKU)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *StockInRepository) CreateTx(tx *sql.Tx, req *model.CreateStockInRequest) (*model.StockIn, error) {
	query := `INSERT INTO stock_in (inventory_id, quantity, notes) VALUES ($1, $2, $3)
			  RETURNING id, inventory_id, quantity, status, notes, created_at, updated_at`
	var item model.StockIn
	err := tx.QueryRow(query, req.InventoryID, req.Quantity, req.Notes).Scan(
		&item.ID, &item.InventoryID, &item.Quantity, &item.Status,
		&item.Notes, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *StockInRepository) UpdateStatusTx(tx *sql.Tx, id, status string) error {
	_, err := tx.Exec(`UPDATE stock_in SET status = $1, updated_at = NOW() WHERE id = $2`, status, id)
	return err
}

func (r *StockInRepository) CreateLogTx(tx *sql.Tx, stockInID, fromStatus, toStatus, notes string) error {
	_, err := tx.Exec(`INSERT INTO stock_in_log (stock_in_id, from_status, to_status, notes) VALUES ($1, $2, $3, $4)`,
		stockInID, fromStatus, toStatus, notes)
	return err
}
