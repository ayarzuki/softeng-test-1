package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"smart-inventory/internal/model"
)

type InventoryRepository struct {
	db *sql.DB
}

func NewInventoryRepository(db *sql.DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) List(filter model.InventoryFilter) ([]model.Inventory, error) {
	query := `SELECT id, name, sku, customer, physical_stock, reserved_stock, 
			  (physical_stock - reserved_stock) as available_stock,
			  created_at, updated_at FROM inventory WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if filter.Name != "" {
		query += fmt.Sprintf(" AND LOWER(name) LIKE LOWER($%d)", argIdx)
		args = append(args, "%"+filter.Name+"%")
		argIdx++
	}
	if filter.SKU != "" {
		query += fmt.Sprintf(" AND LOWER(sku) LIKE LOWER($%d)", argIdx)
		args = append(args, "%"+filter.SKU+"%")
		argIdx++
	}
	if filter.Customer != "" {
		query += fmt.Sprintf(" AND LOWER(customer) LIKE LOWER($%d)", argIdx)
		args = append(args, "%"+filter.Customer+"%")
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.Inventory
	for rows.Next() {
		var item model.Inventory
		if err := rows.Scan(&item.ID, &item.Name, &item.SKU, &item.Customer,
			&item.PhysicalStock, &item.ReservedStock, &item.AvailableStock,
			&item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *InventoryRepository) GetByID(id string) (*model.Inventory, error) {
	query := `SELECT id, name, sku, customer, physical_stock, reserved_stock,
			  (physical_stock - reserved_stock) as available_stock,
			  created_at, updated_at FROM inventory WHERE id = $1`
	var item model.Inventory
	err := r.db.QueryRow(query, id).Scan(&item.ID, &item.Name, &item.SKU, &item.Customer,
		&item.PhysicalStock, &item.ReservedStock, &item.AvailableStock,
		&item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *InventoryRepository) GetByIDTx(tx *sql.Tx, id string) (*model.Inventory, error) {
	query := `SELECT id, name, sku, customer, physical_stock, reserved_stock,
			  (physical_stock - reserved_stock) as available_stock,
			  created_at, updated_at FROM inventory WHERE id = $1 FOR UPDATE`
	var item model.Inventory
	err := tx.QueryRow(query, id).Scan(&item.ID, &item.Name, &item.SKU, &item.Customer,
		&item.PhysicalStock, &item.ReservedStock, &item.AvailableStock,
		&item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *InventoryRepository) Create(item *model.CreateInventoryRequest) (*model.Inventory, error) {
	query := `INSERT INTO inventory (name, sku, customer) VALUES ($1, $2, $3)
			  RETURNING id, name, sku, customer, physical_stock, reserved_stock,
			  (physical_stock - reserved_stock) as available_stock, created_at, updated_at`
	var inv model.Inventory
	err := r.db.QueryRow(query, item.Name, item.SKU, item.Customer).Scan(
		&inv.ID, &inv.Name, &inv.SKU, &inv.Customer,
		&inv.PhysicalStock, &inv.ReservedStock, &inv.AvailableStock,
		&inv.CreatedAt, &inv.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *InventoryRepository) Update(id string, req *model.UpdateInventoryRequest) (*model.Inventory, error) {
	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if req.Name != "" {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, req.Name)
		argIdx++
	}
	if req.SKU != "" {
		setClauses = append(setClauses, fmt.Sprintf("sku = $%d", argIdx))
		args = append(args, req.SKU)
		argIdx++
	}
	if req.Customer != "" {
		setClauses = append(setClauses, fmt.Sprintf("customer = $%d", argIdx))
		args = append(args, req.Customer)
		argIdx++
	}

	if len(setClauses) == 0 {
		return r.GetByID(id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`UPDATE inventory SET %s WHERE id = $%d
		RETURNING id, name, sku, customer, physical_stock, reserved_stock,
		(physical_stock - reserved_stock) as available_stock, created_at, updated_at`,
		strings.Join(setClauses, ", "), argIdx)

	var inv model.Inventory
	err := r.db.QueryRow(query, args...).Scan(
		&inv.ID, &inv.Name, &inv.SKU, &inv.Customer,
		&inv.PhysicalStock, &inv.ReservedStock, &inv.AvailableStock,
		&inv.CreatedAt, &inv.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *InventoryRepository) AdjustStock(id string, quantity int) (*model.Inventory, error) {
	query := `UPDATE inventory SET physical_stock = $1, updated_at = NOW() WHERE id = $2
			  RETURNING id, name, sku, customer, physical_stock, reserved_stock,
			  (physical_stock - reserved_stock) as available_stock, created_at, updated_at`
	var inv model.Inventory
	err := r.db.QueryRow(query, quantity, id).Scan(
		&inv.ID, &inv.Name, &inv.SKU, &inv.Customer,
		&inv.PhysicalStock, &inv.ReservedStock, &inv.AvailableStock,
		&inv.CreatedAt, &inv.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *InventoryRepository) AddPhysicalStockTx(tx *sql.Tx, id string, qty int) error {
	_, err := tx.Exec(`UPDATE inventory SET physical_stock = physical_stock + $1, updated_at = NOW() WHERE id = $2`, qty, id)
	return err
}

func (r *InventoryRepository) AddReservedStockTx(tx *sql.Tx, id string, qty int) error {
	_, err := tx.Exec(`UPDATE inventory SET reserved_stock = reserved_stock + $1, updated_at = NOW() WHERE id = $2`, qty, id)
	return err
}

func (r *InventoryRepository) ReducePhysicalStockTx(tx *sql.Tx, id string, qty int) error {
	_, err := tx.Exec(`UPDATE inventory SET physical_stock = physical_stock - $1, updated_at = NOW() WHERE id = $2`, qty, id)
	return err
}

func (r *InventoryRepository) ReduceReservedStockTx(tx *sql.Tx, id string, qty int) error {
	_, err := tx.Exec(`UPDATE inventory SET reserved_stock = reserved_stock - $1, updated_at = NOW() WHERE id = $2`, qty, id)
	return err
}
