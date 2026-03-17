package handler

import (
	"net/http"

	"smart-inventory/internal/model"
	"smart-inventory/internal/service"

	"github.com/gin-gonic/gin"
)

type StockOutHandler struct {
	svc *service.StockOutService
}

func NewStockOutHandler(svc *service.StockOutService) *StockOutHandler {
	return &StockOutHandler{svc: svc}
}

func (h *StockOutHandler) List(c *gin.Context) {
	items, err := h.svc.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Success: true, Data: items})
}

func (h *StockOutHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	item, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.APIResponse{Success: false, Error: "Stock out not found"})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Success: true, Data: item})
}

func (h *StockOutHandler) Create(c *gin.Context) {
	var req model.CreateStockOutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Success: false, Error: err.Error()})
		return
	}

	item, err := h.svc.Create(&req)
	if err != nil {
		status := http.StatusInternalServerError
		if err == service.ErrInsufficientStock {
			status = http.StatusBadRequest
		}
		c.JSON(status, model.APIResponse{Success: false, Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, model.APIResponse{Success: true, Data: item, Message: "Stock out created (DRAFT), stock reserved"})
}

func (h *StockOutHandler) MoveToInProgress(c *gin.Context) {
	id := c.Param("id")
	var req model.StatusUpdateRequest
	c.ShouldBindJSON(&req)

	if err := h.svc.MoveToInProgress(id, req.Notes); err != nil {
		status := http.StatusInternalServerError
		if err == service.ErrInvalidStatus {
			status = http.StatusBadRequest
		}
		c.JSON(status, model.APIResponse{Success: false, Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Success: true, Message: "Status updated to IN_PROGRESS"})
}

func (h *StockOutHandler) MoveToDone(c *gin.Context) {
	id := c.Param("id")
	var req model.StatusUpdateRequest
	c.ShouldBindJSON(&req)

	if err := h.svc.MoveToDone(id, req.Notes); err != nil {
		status := http.StatusInternalServerError
		if err == service.ErrInvalidStatus {
			status = http.StatusBadRequest
		}
		c.JSON(status, model.APIResponse{Success: false, Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Success: true, Message: "Status updated to DONE, stock deducted from inventory"})
}

func (h *StockOutHandler) Cancel(c *gin.Context) {
	id := c.Param("id")
	var req model.StatusUpdateRequest
	c.ShouldBindJSON(&req)

	if err := h.svc.Cancel(id, req.Notes); err != nil {
		status := http.StatusInternalServerError
		if err == service.ErrAlreadyDone || err == service.ErrAlreadyCancelled {
			status = http.StatusBadRequest
		}
		c.JSON(status, model.APIResponse{Success: false, Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Success: true, Message: "Stock out cancelled, reserved stock released"})
}
