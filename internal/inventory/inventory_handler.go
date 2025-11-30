package inventory

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ItemInRequest struct {
	ItemID uint   `json:"item_id" binding:"required"`
	Qty    int    `json:"qty" binding:"required,gt=0"`
	Note   string `json:"note"`
}

func AddNewItem(c *gin.Context) {
	var request Item
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	service := InventoryService{}
	err := service.AddNewItem(request.Name, request.Stock)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Barang masuk dicatat"})
}

func AddItemInHandler(c *gin.Context) {
	var request ItemInRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	service := InventoryService{}
	err := service.AddItemIn(request.ItemID, request.Qty, request.Note)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Barang masuk dicatat"})
}

func ReportItemInHandler(c *gin.Context) {
	service := InventoryService{}
	result, err := service.GetReports()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}
