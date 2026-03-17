package main

import (
	"log"
	"os"

	"smart-inventory/internal/config"
	"smart-inventory/internal/handler"
	"smart-inventory/internal/middleware"
	"smart-inventory/internal/repository"
	"smart-inventory/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := config.NewDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := config.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Repository layer
	inventoryRepo := repository.NewInventoryRepository(db)
	stockInRepo := repository.NewStockInRepository(db)
	stockOutRepo := repository.NewStockOutRepository(db)
	reportRepo := repository.NewReportRepository(db)

	// Service layer
	inventorySvc := service.NewInventoryService(inventoryRepo)
	stockInSvc := service.NewStockInService(stockInRepo, inventoryRepo, db)
	stockOutSvc := service.NewStockOutService(stockOutRepo, inventoryRepo, db)
	reportSvc := service.NewReportService(reportRepo)

	// Handler layer
	inventoryHandler := handler.NewInventoryHandler(inventorySvc)
	stockInHandler := handler.NewStockInHandler(stockInSvc)
	stockOutHandler := handler.NewStockOutHandler(stockOutSvc)
	reportHandler := handler.NewReportHandler(reportSvc)

	router := gin.Default()
	router.Use(middleware.CORS())

	api := router.Group("/api")
	{
		// Inventory routes
		inv := api.Group("/inventory")
		{
			inv.GET("", inventoryHandler.List)
			inv.GET("/:id", inventoryHandler.GetByID)
			inv.POST("", inventoryHandler.Create)
			inv.PUT("/:id", inventoryHandler.Update)
			inv.PUT("/:id/adjust", inventoryHandler.AdjustStock)
		}

		// Stock In routes
		si := api.Group("/stock-in")
		{
			si.GET("", stockInHandler.List)
			si.GET("/:id", stockInHandler.GetByID)
			si.POST("", stockInHandler.Create)
			si.PUT("/:id/progress", stockInHandler.MoveToInProgress)
			si.PUT("/:id/done", stockInHandler.MoveToDone)
			si.PUT("/:id/cancel", stockInHandler.Cancel)
		}

		// Stock Out routes
		so := api.Group("/stock-out")
		{
			so.GET("", stockOutHandler.List)
			so.GET("/:id", stockOutHandler.GetByID)
			so.POST("", stockOutHandler.Create)
			so.PUT("/:id/progress", stockOutHandler.MoveToInProgress)
			so.PUT("/:id/done", stockOutHandler.MoveToDone)
			so.PUT("/:id/cancel", stockOutHandler.Cancel)
		}

		// Report routes
		rpt := api.Group("/reports")
		{
			rpt.GET("/stock-in", reportHandler.StockInReport)
			rpt.GET("/stock-out", reportHandler.StockOutReport)
			rpt.GET("/transactions/:id", reportHandler.TransactionDetail)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
