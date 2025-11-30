package inventory

import (
	"inventory-system/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

var inventoryService = InventoryService{}

// Add new item
func AddNewItemHandler(c *gin.Context) {
	var req ItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.Response{Success: false, Message: "Data tidak valid", Errors: err.Error()})
		return
	}

	if err := inventoryService.AddNewItem(req.Name, req.Stock); err != nil {
		c.JSON(http.StatusBadRequest, utils.Response{Success: false, Message: "Gagal menambahkan item", Errors: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, utils.Response{Success: true, Message: "Barang berhasil ditambahkan"})
}

// Add item in
func AddItemInHandler(c *gin.Context) {
	var req ItemInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.Response{Success: false, Message: "Data tidak valid", Errors: err.Error()})
		return
	}

	if err := inventoryService.AddItemIn(req.ItemID, req.Qty, req.Note); err != nil {
		c.JSON(http.StatusInternalServerError, utils.Response{Success: false, Message: "Gagal menambahkan item masuk", Errors: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, utils.Response{Success: true, Message: "Barang masuk dicatat"})
}

// Report ItemIn
func ReportItemInHandler(c *gin.Context) {
	result, err := inventoryService.GetReports()
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.Response{Success: false, Message: "Gagal mengambil laporan", Errors: err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.Response{Success: true, Message: "Laporan item masuk", Data: result})
}
