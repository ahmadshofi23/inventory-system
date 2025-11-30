package sale

import (
	"errors"
	"inventory-system/configs"
	"inventory-system/internal/inventory"

	"gorm.io/gorm"
)

func AddItemOut(out *ItemOut) error {
	// cek stok dulu
	var item inventory.Item
	if err := configs.DB.First(&item, out.ItemID).Error; err != nil {
		return errors.New("barang tidak ditemukan")
	}

	if item.Stock < out.Qty {
		return errors.New("stok tidak cukup")
	}

	// simpan transaksi penjualan
	if err := configs.DB.Create(out).Error; err != nil {
		return err
	}

	// update stok berkurang
	return configs.DB.Model(&inventory.Item{}).Where("id = ?", out.ItemID).
		Update("stock", gorm.Expr("stock - ?", out.Qty)).Error
}

func GetAllItemOut() ([]ItemOut, error) {
	var list []ItemOut
	err := configs.DB.Order("id DESC").Find(&list).Error
	return list, err
}
