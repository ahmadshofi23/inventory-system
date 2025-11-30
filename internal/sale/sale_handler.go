package sale

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ItemOutRequest struct {
	ItemID uint   `json:"item_id" binding:"required"`
	Qty    int    `json:"qty" binding:"required,gt=0"`
	Note   string `json:"note"`
}

func AddItemOutHandler(c *gin.Context) {
	var req ItemOutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	service := SaleService{}
	err := service.CreateSale(req.ItemID, req.Qty, req.Note)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Penjualan dicatat & stok berkurang"})
}

func ReportSaleHandler(c *gin.Context) {
	service := SaleService{}
	data, err := service.GetReports()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}
