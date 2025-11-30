package armada

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

var armadaService = ArmadaService{}

func AddArmadaHandler(c *gin.Context) {
	var input Armada
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid", "details": err.Error()})
		return
	}

	if err := armadaService.AddArmada(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Armada berhasil ditambahkan", "data": input})
}

func ListArmadaHandler(c *gin.Context) {
	list, err := armadaService.GetAllArmada()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"total": len(list), "data": list})
}

func AddArmadaCostHandler(c *gin.Context) {
	var input ArmadaCost
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data biaya tidak valid", "details": err.Error()})
		return
	}

	if err := armadaService.AddArmadaCost(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Biaya armada berhasil ditambahkan", "data": input})
}

func ArmadaCostReportHandler(c *gin.Context) {
	start := c.Query("start")
	end := c.Query("end")
	if start == "" || end == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter start dan end wajib diisi"})
		return
	}

	list, err := armadaService.GetArmadaCostReport(start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"range": start + " → " + end,
		"total": len(list),
		"data":  list,
	})
}
