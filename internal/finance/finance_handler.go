package finance

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GET /finance/report?start=2025-01-01&end=2025-01-31
func FinancialReportHandler(c *gin.Context) {
	start := c.Query("start")
	end := c.Query("end")

	if start == "" || end == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Parameter start dan end wajib diisi",
		})
		return
	}

	report, err := financeService.GetReport(start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengambil laporan keuangan",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Laporan keuangan berhasil dimuat",
		"range":   start + " → " + end,
		"report":  report,
	})
}
