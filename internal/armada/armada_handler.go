package armada

import (
	"net/http"

	"inventory-system/internal/utils"

	"github.com/gin-gonic/gin"
)

var armadaService = ArmadaService{}

// Tambah Armada
func AddArmadaHandler(c *gin.Context) {
	var input Armada
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.Response{
			Success: false, Message: "Data tidak valid", Errors: err.Error(),
		})
		return
	}

	if err := armadaService.AddArmada(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.Response{
			Success: false, Message: "Gagal menambahkan armada", Errors: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, utils.Response{
		Success: true, Message: "Armada berhasil ditambahkan", Data: input,
	})
}

// List Armada
func ListArmadaHandler(c *gin.Context) {
	list, err := armadaService.GetAllArmada()
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.Response{
			Success: false, Message: "Gagal mengambil data armada", Errors: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, utils.Response{
		Success: true, Data: list, Message: "Daftar armada",
	})
}

// Tambah Biaya Armada
func AddArmadaCostHandler(c *gin.Context) {
	var input ArmadaCost
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.Response{
			Success: false, Message: "Data biaya tidak valid", Errors: err.Error(),
		})
		return
	}

	if err := armadaService.AddArmadaCost(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.Response{
			Success: false, Message: "Gagal menambahkan biaya armada", Errors: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, utils.Response{
		Success: true, Message: "Biaya armada berhasil ditambahkan", Data: input,
	})
}

// Laporan Biaya Armada
func ArmadaCostReportHandler(c *gin.Context) {
	start := c.Query("start")
	end := c.Query("end")
	if start == "" || end == "" {
		c.JSON(http.StatusBadRequest, utils.Response{
			Success: false, Message: "Parameter start dan end wajib diisi",
		})
		return
	}

	list, err := armadaService.GetArmadaCostReport(start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.Response{
			Success: false, Message: "Gagal mengambil laporan biaya armada", Errors: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, utils.Response{
		Success: true, Message: "Laporan biaya armada", Data: list,
	})
}
