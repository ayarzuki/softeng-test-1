package service

import "errors"

var (
	ErrInvalidStatus    = errors.New("invalid status transition")
	ErrAlreadyDone      = errors.New("transaction already completed")
	ErrAlreadyCancelled = errors.New("transaction already cancelled")
	ErrInsufficientStock = errors.New("insufficient available stock")
	ErrInvalidQuantity  = errors.New("invalid quantity")
)
