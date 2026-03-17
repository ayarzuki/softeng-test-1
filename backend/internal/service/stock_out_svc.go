package service

import (
	"database/sql"
	"fmt"

	"smart-inventory/internal/model"
	"smart-inventory/internal/repository"
)

type StockOutService struct {
	stockOutRepo  *repository.StockOutRepository
	inventoryRepo *repository.InventoryRepository
	db            *sql.DB
}

func NewStockOutService(stockOutRepo *repository.StockOutRepository, inventoryRepo *repository.InventoryRepository, db *sql.DB) *StockOutService {
	return &StockOutService{
		stockOutRepo:  stockOutRepo,
		inventoryRepo: inventoryRepo,
		db:            db,
	}
}

func (s *StockOutService) List() ([]model.StockOut, error) {
	return s.stockOutRepo.List()
}

func (s *StockOutService) GetByID(id string) (*model.StockOut, error) {
	return s.stockOutRepo.GetByID(id)
}

// Create implements the Two-Phase Commitment - Stage 1: Allocation (Draft).
// 1. Checks if sufficient available stock exists
// 2. Creates a DRAFT stock-out record
// 3. Reserves the stock (increases reserved_stock) so other orders can't take it
// All within a single transaction with row-level locking to prevent race conditions.
func (s *StockOutService) Create(req *model.CreateStockOutRequest) (*model.StockOut, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Lock the inventory row and check available stock
	inv, err := s.inventoryRepo.GetByIDTx(tx, req.InventoryID)
	if err != nil {
		return nil, fmt.Errorf("inventory not found: %w", err)
	}

	// Check available stock (physical - reserved)
	if inv.AvailableStock < req.Quantity {
		return nil, ErrInsufficientStock
	}

	// Create DRAFT stock out
	item, err := s.stockOutRepo.CreateTx(tx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create stock out: %w", err)
	}

	// Reserve stock - increase reserved_stock so this quantity
	// cannot be allocated to other orders (Two-Phase Commit - Phase 1)
	err = s.inventoryRepo.AddReservedStockTx(tx, req.InventoryID, req.Quantity)
	if err != nil {
		return nil, fmt.Errorf("failed to reserve stock: %w", err)
	}

	// Log creation
	err = s.stockOutRepo.CreateLogTx(tx, item.ID, "", "DRAFT", "Stock out draft created, stock reserved")
	if err != nil {
		return nil, fmt.Errorf("failed to create log: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return item, nil
}

// MoveToInProgress implements Two-Phase Commitment - Stage 2: Execution.
// Transitions from DRAFT/ALLOCATED to IN_PROGRESS (packing/delivery phase).
func (s *StockOutService) MoveToInProgress(id string, notes string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	item, err := s.stockOutRepo.GetByIDTx(tx, id)
	if err != nil {
		return fmt.Errorf("stock out not found: %w", err)
	}

	if item.Status != "DRAFT" && item.Status != "ALLOCATED" {
		return ErrInvalidStatus
	}

	oldStatus := item.Status
	err = s.stockOutRepo.UpdateStatusTx(tx, id, "IN_PROGRESS")
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	err = s.stockOutRepo.CreateLogTx(tx, id, oldStatus, "IN_PROGRESS", notes)
	if err != nil {
		return fmt.Errorf("failed to create log: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// MoveToDone completes the stock out. This physically removes the stock
// from inventory (reduces physical_stock) and releases the reservation
// (reduces reserved_stock). Everything runs in a single transaction.
func (s *StockOutService) MoveToDone(id string, notes string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	item, err := s.stockOutRepo.GetByIDTx(tx, id)
	if err != nil {
		return fmt.Errorf("stock out not found: %w", err)
	}

	if item.Status != "IN_PROGRESS" {
		return ErrInvalidStatus
	}

	// Update status to DONE
	err = s.stockOutRepo.UpdateStatusTx(tx, id, "DONE")
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	// Reduce physical stock (goods leave the warehouse)
	err = s.inventoryRepo.ReducePhysicalStockTx(tx, item.InventoryID, item.Quantity)
	if err != nil {
		return fmt.Errorf("failed to reduce physical stock: %w", err)
	}

	// Release reservation
	err = s.inventoryRepo.ReduceReservedStockTx(tx, item.InventoryID, item.Quantity)
	if err != nil {
		return fmt.Errorf("failed to release reserved stock: %w", err)
	}

	err = s.stockOutRepo.CreateLogTx(tx, id, "IN_PROGRESS", "DONE", notes)
	if err != nil {
		return fmt.Errorf("failed to create log: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// Cancel cancels a stock out and performs rollback of reserved stock.
// If the status is DRAFT, ALLOCATED, or IN_PROGRESS, the reserved stock
// is returned to the available pool. Cannot cancel if already DONE.
func (s *StockOutService) Cancel(id string, notes string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	item, err := s.stockOutRepo.GetByIDTx(tx, id)
	if err != nil {
		return fmt.Errorf("stock out not found: %w", err)
	}

	if item.Status == "DONE" {
		return ErrAlreadyDone
	}
	if item.Status == "CANCELLED" {
		return ErrAlreadyCancelled
	}

	oldStatus := item.Status

	// Rollback: release the reserved stock back to available
	err = s.inventoryRepo.ReduceReservedStockTx(tx, item.InventoryID, item.Quantity)
	if err != nil {
		return fmt.Errorf("failed to rollback reserved stock: %w", err)
	}

	err = s.stockOutRepo.UpdateStatusTx(tx, id, "CANCELLED")
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	err = s.stockOutRepo.CreateLogTx(tx, id, oldStatus, "CANCELLED", notes)
	if err != nil {
		return fmt.Errorf("failed to create log: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
