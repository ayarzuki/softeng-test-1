package service

import (
	"database/sql"
	"fmt"

	"smart-inventory/internal/model"
	"smart-inventory/internal/repository"
)

type StockInService struct {
	stockInRepo   *repository.StockInRepository
	inventoryRepo *repository.InventoryRepository
	db            *sql.DB
}

func NewStockInService(stockInRepo *repository.StockInRepository, inventoryRepo *repository.InventoryRepository, db *sql.DB) *StockInService {
	return &StockInService{
		stockInRepo:   stockInRepo,
		inventoryRepo: inventoryRepo,
		db:            db,
	}
}

func (s *StockInService) List() ([]model.StockIn, error) {
	return s.stockInRepo.List()
}

func (s *StockInService) GetByID(id string) (*model.StockIn, error) {
	return s.stockInRepo.GetByID(id)
}

// Create creates a new stock in record within a database transaction.
// This ensures atomicity: both the stock_in record and its log entry
// are created together, or neither is created if an error occurs.
func (s *StockInService) Create(req *model.CreateStockInRequest) (*model.StockIn, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Verify inventory exists (with row lock to prevent race conditions)
	_, err = s.inventoryRepo.GetByIDTx(tx, req.InventoryID)
	if err != nil {
		return nil, fmt.Errorf("inventory not found: %w", err)
	}

	item, err := s.stockInRepo.CreateTx(tx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create stock in: %w", err)
	}

	// Log the creation
	err = s.stockInRepo.CreateLogTx(tx, item.ID, "", "CREATED", "Stock in created")
	if err != nil {
		return nil, fmt.Errorf("failed to create log: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return item, nil
}

// MoveToInProgress transitions status from CREATED to IN_PROGRESS.
// Uses a database transaction with row-level locking (SELECT FOR UPDATE)
// to prevent race conditions when multiple requests try to update the same record.
func (s *StockInService) MoveToInProgress(id string, notes string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	item, err := s.stockInRepo.GetByIDTx(tx, id)
	if err != nil {
		return fmt.Errorf("stock in not found: %w", err)
	}

	if item.Status != "CREATED" {
		return ErrInvalidStatus
	}

	err = s.stockInRepo.UpdateStatusTx(tx, id, "IN_PROGRESS")
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	err = s.stockInRepo.CreateLogTx(tx, id, "CREATED", "IN_PROGRESS", notes)
	if err != nil {
		return fmt.Errorf("failed to create log: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// MoveToDone transitions status from IN_PROGRESS to DONE.
// CRITICAL: This is the ONLY point where physical_stock is incremented.
// The entire operation (status update + inventory update + log) runs in
// a single database transaction to ensure data consistency. If any step
// fails, all changes are rolled back automatically.
func (s *StockInService) MoveToDone(id string, notes string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	item, err := s.stockInRepo.GetByIDTx(tx, id)
	if err != nil {
		return fmt.Errorf("stock in not found: %w", err)
	}

	if item.Status != "IN_PROGRESS" {
		return ErrInvalidStatus
	}

	// Update status to DONE
	err = s.stockInRepo.UpdateStatusTx(tx, id, "DONE")
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	// Add physical stock to inventory - this is the key business rule:
	// stock is ONLY added when the stock-in is DONE
	err = s.inventoryRepo.AddPhysicalStockTx(tx, item.InventoryID, item.Quantity)
	if err != nil {
		return fmt.Errorf("failed to update inventory: %w", err)
	}

	err = s.stockInRepo.CreateLogTx(tx, id, "IN_PROGRESS", "DONE", notes)
	if err != nil {
		return fmt.Errorf("failed to create log: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// Cancel cancels a stock in record. Can only cancel if status is not DONE.
func (s *StockInService) Cancel(id string, notes string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	item, err := s.stockInRepo.GetByIDTx(tx, id)
	if err != nil {
		return fmt.Errorf("stock in not found: %w", err)
	}

	if item.Status == "DONE" {
		return ErrAlreadyDone
	}
	if item.Status == "CANCELLED" {
		return ErrAlreadyCancelled
	}

	oldStatus := item.Status
	err = s.stockInRepo.UpdateStatusTx(tx, id, "CANCELLED")
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	err = s.stockInRepo.CreateLogTx(tx, id, oldStatus, "CANCELLED", notes)
	if err != nil {
		return fmt.Errorf("failed to create log: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
