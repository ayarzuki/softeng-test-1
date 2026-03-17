package service

import (
	"smart-inventory/internal/model"
	"smart-inventory/internal/repository"
)

type InventoryService struct {
	repo *repository.InventoryRepository
}

func NewInventoryService(repo *repository.InventoryRepository) *InventoryService {
	return &InventoryService{repo: repo}
}

func (s *InventoryService) List(filter model.InventoryFilter) ([]model.Inventory, error) {
	return s.repo.List(filter)
}

func (s *InventoryService) GetByID(id string) (*model.Inventory, error) {
	return s.repo.GetByID(id)
}

func (s *InventoryService) Create(req *model.CreateInventoryRequest) (*model.Inventory, error) {
	return s.repo.Create(req)
}

func (s *InventoryService) Update(id string, req *model.UpdateInventoryRequest) (*model.Inventory, error) {
	return s.repo.Update(id, req)
}

func (s *InventoryService) AdjustStock(id string, req *model.AdjustStockRequest) (*model.Inventory, error) {
	if req.Quantity < 0 {
		return nil, ErrInvalidQuantity
	}
	return s.repo.AdjustStock(id, req.Quantity)
}
