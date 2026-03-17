package repository

import (
	"database/sql"

	"smart-inventory/internal/model"
)

type ReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (r *ReportRepository) GetStockInTransactions() ([]model.TransactionReport, error) {
	query := `SELECT si.id, 'STOCK_IN' as type, si.inventory_id, i.name, i.sku, si.quantity, si.status, si.notes, si.created_at, si.updated_at
			  FROM stock_in si JOIN inventory i ON si.inventory_id = i.id
			  WHERE si.status = 'DONE'
			  ORDER BY si.updated_at DESC`
	return r.queryTransactions(query)
}

func (r *ReportRepository) GetStockOutTransactions() ([]model.TransactionReport, error) {
	query := `SELECT so.id, 'STOCK_OUT' as type, so.inventory_id, i.name, i.sku, so.quantity, so.status, so.notes, so.created_at, so.updated_at
			  FROM stock_out so JOIN inventory i ON so.inventory_id = i.id
			  WHERE so.status = 'DONE'
			  ORDER BY so.updated_at DESC`
	return r.queryTransactions(query)
}

func (r *ReportRepository) queryTransactions(query string) ([]model.TransactionReport, error) {
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []model.TransactionReport
	for rows.Next() {
		var rpt model.TransactionReport
		if err := rows.Scan(&rpt.ID, &rpt.Type, &rpt.InventoryID, &rpt.ItemName, &rpt.ItemSKU,
			&rpt.Quantity, &rpt.Status, &rpt.Notes, &rpt.CreatedAt, &rpt.UpdatedAt); err != nil {
			return nil, err
		}
		reports = append(reports, rpt)
	}
	return reports, nil
}

func (r *ReportRepository) GetTransactionDetail(id string) (*model.TransactionReport, error) {
	// Try stock_in first
	query := `SELECT si.id, 'STOCK_IN' as type, si.inventory_id, i.name, i.sku, si.quantity, si.status, si.notes, si.created_at, si.updated_at
			  FROM stock_in si JOIN inventory i ON si.inventory_id = i.id WHERE si.id = $1 AND si.status = 'DONE'`
	var rpt model.TransactionReport
	err := r.db.QueryRow(query, id).Scan(&rpt.ID, &rpt.Type, &rpt.InventoryID, &rpt.ItemName, &rpt.ItemSKU,
		&rpt.Quantity, &rpt.Status, &rpt.Notes, &rpt.CreatedAt, &rpt.UpdatedAt)
	if err == nil {
		logs, _ := r.getStockInLogs(id)
		rpt.Logs = logs
		return &rpt, nil
	}

	// Try stock_out
	query = `SELECT so.id, 'STOCK_OUT' as type, so.inventory_id, i.name, i.sku, so.quantity, so.status, so.notes, so.created_at, so.updated_at
			 FROM stock_out so JOIN inventory i ON so.inventory_id = i.id WHERE so.id = $1 AND so.status = 'DONE'`
	err = r.db.QueryRow(query, id).Scan(&rpt.ID, &rpt.Type, &rpt.InventoryID, &rpt.ItemName, &rpt.ItemSKU,
		&rpt.Quantity, &rpt.Status, &rpt.Notes, &rpt.CreatedAt, &rpt.UpdatedAt)
	if err != nil {
		return nil, err
	}

	logs, _ := r.getStockOutLogs(id)
	rpt.Logs = logs
	return &rpt, nil
}

func (r *ReportRepository) getStockInLogs(stockInID string) ([]model.StockLog, error) {
	query := `SELECT id, stock_in_id, from_status, to_status, notes, created_at FROM stock_in_log WHERE stock_in_id = $1 ORDER BY created_at ASC`
	rows, err := r.db.Query(query, stockInID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []model.StockLog
	for rows.Next() {
		var log model.StockLog
		if err := rows.Scan(&log.ID, &log.RefID, &log.FromStatus, &log.ToStatus, &log.Notes, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func (r *ReportRepository) getStockOutLogs(stockOutID string) ([]model.StockLog, error) {
	query := `SELECT id, stock_out_id, from_status, to_status, notes, created_at FROM stock_out_log WHERE stock_out_id = $1 ORDER BY created_at ASC`
	rows, err := r.db.Query(query, stockOutID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []model.StockLog
	for rows.Next() {
		var log model.StockLog
		if err := rows.Scan(&log.ID, &log.RefID, &log.FromStatus, &log.ToStatus, &log.Notes, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}
