package main

import (
	"inventory-system/configs"
	"inventory-system/internal/armada"
	"inventory-system/internal/auth"
	"inventory-system/internal/finance"
	"inventory-system/internal/inventory"
	"inventory-system/internal/middleware"
	"inventory-system/internal/sale"

	"github.com/gin-gonic/gin"
)

func main() {
	configs.ConnectDB()

	// RUN MIGRATE
	configs.DB.AutoMigrate(
		&inventory.Item{},
		&inventory.ItemIn{},
		&auth.User{},
		&sale.ItemOut{},
		&armada.ArmadaCost{},
	)

	r := gin.Default()

	// Grup API utama
	api := r.Group("/api")

	// Auth routes -> /api/auth/*
	auth.AuthRoutes(api.Group("/auth"))

	// Inventory Routes -> /api/inventory/*
	inventoryRoutes := api.Group("/inventory", middleware.AuthMiddleware())
	{
		inventoryRoutes.POST("/add-item", inventory.AddNewItemHandler)
		inventoryRoutes.POST("/add-itemIn", inventory.AddItemInHandler)
		inventoryRoutes.GET("/report", inventory.ReportItemInHandler)

		// PHASE 4
		inventoryRoutes.POST("/sale", sale.AddItemOutHandler)
		inventoryRoutes.GET("/sale/report", sale.ReportSaleHandler)
	}

	armadaRoutes := api.Group("/armada", middleware.AuthMiddleware())
	{
		armadaRoutes.POST("/add", armada.AddArmadaHandler)
		armadaRoutes.GET("/list", armada.ListArmadaHandler)

		armadaRoutes.POST("/cost/add", armada.AddArmadaCostHandler)
		armadaRoutes.GET("/cost/report", armada.ArmadaCostReportHandler)
	}

	financeRoute := api.Group("/finance", middleware.AuthMiddleware())
	{
		financeRoute.GET("/report", finance.FinancialReportHandler)
	}

	r.Run(":8080")
}
