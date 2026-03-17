package repository

import (
	"database/sql"

	"smart-inventory/internal/model"
)

type StockOutRepository struct {
	db *sql.DB
}

func NewStockOutRepository(db *sql.DB) *StockOutRepository {
	return &StockOutRepository{db: db}
}

func (r *StockOutRepository) List() ([]model.StockOut, error) {
	query := `SELECT so.id, so.inventory_id, so.quantity, so.status, so.notes, so.created_at, so.updated_at,
			  i.name, i.sku
			  FROM stock_out so JOIN inventory i ON so.inventory_id = i.id
			  ORDER BY so.created_at DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.StockOut
	for rows.Next() {
		var item model.StockOut
		if err := rows.Scan(&item.ID, &item.InventoryID, &item.Quantity, &item.Status,
			&item.Notes, &item.CreatedAt, &item.UpdatedAt, &item.ItemName, &item.ItemSKU); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *StockOutRepository) GetByID(id string) (*model.StockOut, error) {
	query := `SELECT so.id, so.inventory_id, so.quantity, so.status, so.notes, so.created_at, so.updated_at,
			  i.name, i.sku
			  FROM stock_out so JOIN inventory i ON so.inventory_id = i.id WHERE so.id = $1`
	var item model.StockOut
	err := r.db.QueryRow(query, id).Scan(&item.ID, &item.InventoryID, &item.Quantity, &item.Status,
		&item.Notes, &item.CreatedAt, &item.UpdatedAt, &item.ItemName, &item.ItemSKU)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *StockOutRepository) GetByIDTx(tx *sql.Tx, id string) (*model.StockOut, error) {
	query := `SELECT so.id, so.inventory_id, so.quantity, so.status, so.notes, so.created_at, so.updated_at,
			  i.name, i.sku
			  FROM stock_out so JOIN inventory i ON so.inventory_id = i.id WHERE so.id = $1 FOR UPDATE OF so`
	var item model.StockOut
	err := tx.QueryRow(query, id).Scan(&item.ID, &item.InventoryID, &item.Quantity, &item.Status,
		&item.Notes, &item.CreatedAt, &item.UpdatedAt, &item.ItemName, &item.ItemSKU)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *StockOutRepository) CreateTx(tx *sql.Tx, req *model.CreateStockOutRequest) (*model.StockOut, error) {
	query := `INSERT INTO stock_out (inventory_id, quantity, status, notes) VALUES ($1, $2, 'DRAFT', $3)
			  RETURNING id, inventory_id, quantity, status, notes, created_at, updated_at`
	var item model.StockOut
	err := tx.QueryRow(query, req.InventoryID, req.Quantity, req.Notes).Scan(
		&item.ID, &item.InventoryID, &item.Quantity, &item.Status,
		&item.Notes, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *StockOutRepository) UpdateStatusTx(tx *sql.Tx, id, status string) error {
	_, err := tx.Exec(`UPDATE stock_out SET status = $1, updated_at = NOW() WHERE id = $2`, status, id)
	return err
}

func (r *StockOutRepository) CreateLogTx(tx *sql.Tx, stockOutID, fromStatus, toStatus, notes string) error {
	_, err := tx.Exec(`INSERT INTO stock_out_log (stock_out_id, from_status, to_status, notes) VALUES ($1, $2, $3, $4)`,
		stockOutID, fromStatus, toStatus, notes)
	return err
}
