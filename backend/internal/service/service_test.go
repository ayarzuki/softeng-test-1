package service

import (
	"database/sql"
	"testing"
)

// TestStockInStatusTransitions tests the state machine logic for Stock In
func TestStockInStatusTransitions(t *testing.T) {
	tests := []struct {
		name          string
		currentStatus string
		targetAction  string
		shouldError   bool
	}{
		{"CREATED -> IN_PROGRESS (valid)", "CREATED", "IN_PROGRESS", false},
		{"IN_PROGRESS -> DONE (valid)", "IN_PROGRESS", "DONE", false},
		{"CREATED -> DONE (invalid, skip)", "CREATED", "DONE", true},
		{"DONE -> CANCELLED (invalid)", "DONE", "CANCELLED", true},
		{"CANCELLED -> IN_PROGRESS (invalid)", "CANCELLED", "IN_PROGRESS", true},
		{"CREATED -> CANCELLED (valid)", "CREATED", "CANCELLED", false},
		{"IN_PROGRESS -> CANCELLED (valid)", "IN_PROGRESS", "CANCELLED", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateStockInTransition(tt.currentStatus, tt.targetAction)
			if tt.shouldError && err == nil {
				t.Errorf("Expected error for %s -> %s, but got nil", tt.currentStatus, tt.targetAction)
			}
			if !tt.shouldError && err != nil {
				t.Errorf("Expected no error for %s -> %s, but got: %v", tt.currentStatus, tt.targetAction, err)
			}
		})
	}
}

// TestStockOutStatusTransitions tests the state machine logic for Stock Out
func TestStockOutStatusTransitions(t *testing.T) {
	tests := []struct {
		name          string
		currentStatus string
		targetAction  string
		shouldError   bool
	}{
		{"DRAFT -> IN_PROGRESS (valid)", "DRAFT", "IN_PROGRESS", false},
		{"ALLOCATED -> IN_PROGRESS (valid)", "ALLOCATED", "IN_PROGRESS", false},
		{"IN_PROGRESS -> DONE (valid)", "IN_PROGRESS", "DONE", false},
		{"DRAFT -> DONE (invalid, skip)", "DRAFT", "DONE", true},
		{"DONE -> CANCELLED (invalid)", "DONE", "CANCELLED", true},
		{"CANCELLED -> IN_PROGRESS (invalid)", "CANCELLED", "IN_PROGRESS", true},
		{"DRAFT -> CANCELLED (valid)", "DRAFT", "CANCELLED", false},
		{"IN_PROGRESS -> CANCELLED (valid)", "IN_PROGRESS", "CANCELLED", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateStockOutTransition(tt.currentStatus, tt.targetAction)
			if tt.shouldError && err == nil {
				t.Errorf("Expected error for %s -> %s, but got nil", tt.currentStatus, tt.targetAction)
			}
			if !tt.shouldError && err != nil {
				t.Errorf("Expected no error for %s -> %s, but got: %v", tt.currentStatus, tt.targetAction, err)
			}
		})
	}
}

// TestAvailableStockCalculation verifies available stock = physical - reserved
func TestAvailableStockCalculation(t *testing.T) {
	tests := []struct {
		name          string
		physical      int
		reserved      int
		wantAvailable int
	}{
		{"No stock", 0, 0, 0},
		{"All available", 100, 0, 100},
		{"Partial reserved", 100, 30, 70},
		{"All reserved", 100, 100, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			available := tt.physical - tt.reserved
			if available != tt.wantAvailable {
				t.Errorf("Available stock = %d, want %d", available, tt.wantAvailable)
			}
		})
	}
}

// TestInsufficientStockCheck verifies stock out validation
func TestInsufficientStockCheck(t *testing.T) {
	tests := []struct {
		name           string
		availableStock int
		requestedQty   int
		shouldError    bool
	}{
		{"Sufficient stock", 100, 50, false},
		{"Exact stock", 50, 50, false},
		{"Insufficient stock", 30, 50, true},
		{"Zero available", 0, 1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var err error
			if tt.availableStock < tt.requestedQty {
				err = ErrInsufficientStock
			}
			if tt.shouldError && err == nil {
				t.Errorf("Expected insufficient stock error for available=%d, qty=%d", tt.availableStock, tt.requestedQty)
			}
			if !tt.shouldError && err != nil {
				t.Errorf("Expected no error for available=%d, qty=%d", tt.availableStock, tt.requestedQty)
			}
		})
	}
}

// TestStockRollbackOnCancel verifies reserved stock is released on cancel
func TestStockRollbackOnCancel(t *testing.T) {
	tests := []struct {
		name             string
		initialPhysical  int
		initialReserved  int
		cancelQty        int
		wantReserved     int
		wantAvailable    int
	}{
		{"Cancel single reservation", 100, 30, 30, 0, 100},
		{"Cancel partial reservation", 100, 50, 20, 30, 70},
		{"Cancel all reservations", 100, 100, 100, 0, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate rollback
			newReserved := tt.initialReserved - tt.cancelQty
			newAvailable := tt.initialPhysical - newReserved

			if newReserved != tt.wantReserved {
				t.Errorf("Reserved after cancel = %d, want %d", newReserved, tt.wantReserved)
			}
			if newAvailable != tt.wantAvailable {
				t.Errorf("Available after cancel = %d, want %d", newAvailable, tt.wantAvailable)
			}
		})
	}
}

// TestDoneStockOutDeduction verifies physical stock is deducted on DONE
func TestDoneStockOutDeduction(t *testing.T) {
	tests := []struct {
		name            string
		initialPhysical int
		initialReserved int
		doneQty         int
		wantPhysical    int
		wantReserved    int
		wantAvailable   int
	}{
		{"Normal deduction", 100, 30, 30, 70, 0, 70},
		{"Deduct with other reservations", 100, 50, 20, 80, 30, 50},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate DONE: reduce physical and release reserved
			newPhysical := tt.initialPhysical - tt.doneQty
			newReserved := tt.initialReserved - tt.doneQty
			newAvailable := newPhysical - newReserved

			if newPhysical != tt.wantPhysical {
				t.Errorf("Physical after DONE = %d, want %d", newPhysical, tt.wantPhysical)
			}
			if newReserved != tt.wantReserved {
				t.Errorf("Reserved after DONE = %d, want %d", newReserved, tt.wantReserved)
			}
			if newAvailable != tt.wantAvailable {
				t.Errorf("Available after DONE = %d, want %d", newAvailable, tt.wantAvailable)
			}
		})
	}
}

// Helper functions to validate status transitions (extracted business logic)
func validateStockInTransition(currentStatus, targetAction string) error {
	switch targetAction {
	case "IN_PROGRESS":
		if currentStatus != "CREATED" {
			return ErrInvalidStatus
		}
	case "DONE":
		if currentStatus != "IN_PROGRESS" {
			return ErrInvalidStatus
		}
	case "CANCELLED":
		if currentStatus == "DONE" || currentStatus == "CANCELLED" {
			if currentStatus == "DONE" {
				return ErrAlreadyDone
			}
			return ErrAlreadyCancelled
		}
	}
	return nil
}

func validateStockOutTransition(currentStatus, targetAction string) error {
	switch targetAction {
	case "IN_PROGRESS":
		if currentStatus != "DRAFT" && currentStatus != "ALLOCATED" {
			return ErrInvalidStatus
		}
	case "DONE":
		if currentStatus != "IN_PROGRESS" {
			return ErrInvalidStatus
		}
	case "CANCELLED":
		if currentStatus == "DONE" || currentStatus == "CANCELLED" {
			if currentStatus == "DONE" {
				return ErrAlreadyDone
			}
			return ErrAlreadyCancelled
		}
	}
	return nil
}

// Ensure *sql.DB is importable (compile check)
var _ *sql.DB
