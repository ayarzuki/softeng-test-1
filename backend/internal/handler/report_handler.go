package handler

import (
	"net/http"

	"smart-inventory/internal/model"
	"smart-inventory/internal/service"

	"github.com/gin-gonic/gin"
)

type ReportHandler struct {
	svc *service.ReportService
}

func NewReportHandler(svc *service.ReportService) *ReportHandler {
	return &ReportHandler{svc: svc}
}

func (h *ReportHandler) StockInReport(c *gin.Context) {
	reports, err := h.svc.GetStockInReport()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Success: true, Data: reports})
}

func (h *ReportHandler) StockOutReport(c *gin.Context) {
	reports, err := h.svc.GetStockOutReport()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Success: true, Data: reports})
}

func (h *ReportHandler) TransactionDetail(c *gin.Context) {
	id := c.Param("id")
	report, err := h.svc.GetTransactionDetail(id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.APIResponse{Success: false, Error: "Transaction not found or not yet completed"})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Success: true, Data: report})
}
