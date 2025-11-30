package sale

import (
	"inventory-system/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ItemOutRequest struct {
	ItemID uint    `json:"item_id" binding:"required"`
	Qty    int     `json:"qty" binding:"required,gt=0"`
	Price  float64 `json:"price" binding:"required,gt=0"` // ← WAJIB
	Note   string  `json:"note"`
}

func AddItemOutHandler(c *gin.Context) {
	var req ItemOutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	service := SaleService{}
	err := service.CreateSale(req.ItemID, req.Qty, req.Price, req.Note)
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
		c.JSON(http.StatusInternalServerError, utils.Response{Success: false, Message: "Gagal mengambil laporan penjualan"})
		return
	}

	c.JSON(http.StatusOK, utils.Response{Success: true, Message: "Laporan Penajualan Barang", Data: data})
}
func ReportSaleByDateHandler(c *gin.Context) {
	from := c.Query("from")
	to := c.Query("to")

	if from == "" || to == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tanggal from & to wajib diisi"})
		return
	}

	data, err := GetItemOutRange(from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func ReportSaleSummaryHandler(c *gin.Context) {
	service := SaleService{}
	data, err := service.GetReportSummary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}
