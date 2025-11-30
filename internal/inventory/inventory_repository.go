package inventory

import (
	"inventory-system/configs"

	"gorm.io/gorm"
)

// Create new item
func CreateItem(item *Item) error {
	return configs.DB.Create(item).Error
}

// Add Item IN
func AddItemIn(in *ItemIn) error {
	// Insert data transaksi barang masuk
	if err := configs.DB.Create(in).Error; err != nil {
		return err
	}

	// Update stok bertambah
	return configs.DB.Model(&Item{}).
		Where("id = ?", in.ItemID).
		Update("stock", gorm.Expr("stock + ?", in.Qty)).Error
}

// Get all ItemIn + Include Item
func GetAllItemIn() ([]ItemIn, error) {
	var list []ItemIn
	err := configs.DB.Preload("Item").Order("id DESC").Find(&list).Error
	return list, err
}
