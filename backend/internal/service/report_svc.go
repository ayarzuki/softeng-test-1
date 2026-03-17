package service

import (
	"smart-inventory/internal/model"
	"smart-inventory/internal/repository"
)

type ReportService struct {
	repo *repository.ReportRepository
}

func NewReportService(repo *repository.ReportRepository) *ReportService {
	return &ReportService{repo: repo}
}

func (s *ReportService) GetStockInReport() ([]model.TransactionReport, error) {
	return s.repo.GetStockInTransactions()
}

func (s *ReportService) GetStockOutReport() ([]model.TransactionReport, error) {
	return s.repo.GetStockOutTransactions()
}

func (s *ReportService) GetTransactionDetail(id string) (*model.TransactionReport, error) {
	return s.repo.GetTransactionDetail(id)
}
