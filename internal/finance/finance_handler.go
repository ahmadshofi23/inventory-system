package finance

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// var financeService = FinanceService{}

func FinancialReportHandler(c *gin.Context) {
	start := c.Query("start")
	end := c.Query("end")

	if start == "" || end == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter start dan end wajib diisi"})
		return
	}

	report, err := financeService.GetReport(start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": report,
	})
}
