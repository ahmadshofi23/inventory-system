package inventory

import (
	"inventory-system/configs"

	"gorm.io/gorm"
)

func CreateItem(item *Item) error {
	return configs.DB.Create(item).Error
}

func AddItemIn(in *ItemIn) error {
	// tambah data pemasukan
	if err := configs.DB.Create(in).Error; err != nil {
		return err
	}

	// update stok barang
	return configs.DB.Model(&Item{}).Where("id = ?", in.ItemID).
		Update("stock", gorm.Expr("stock + ?", in.Qty)).Error
}

func GetAllItemIn() ([]ItemIn, error) {
	var list []ItemIn
	err := configs.DB.Order("id DESC").Find(&list).Error
	return list, err
}
