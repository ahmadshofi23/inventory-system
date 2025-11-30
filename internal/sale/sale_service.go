package sale

import (
	"errors"
	"inventory-system/configs"
	"inventory-system/internal/inventory"
)

type SaleService struct{}

func (s SaleService) CreateSale(itemID uint, qty int, price float64, note string) error {
	var item inventory.Item
	if err := configs.DB.First(&item, itemID).Error; err != nil {
		return errors.New("barang tidak ditemukan")
	}

	data := ItemOut{
		ItemID: itemID,
		Qty:    qty,
		Price:  price,
		Note:   note,
	}

	return AddItemOut(&data)
}

func GetItemOutRange(from, to string) ([]ItemOut, error) {
	var result []ItemOut
	err := configs.DB.Where("created_at BETWEEN ? AND ?", from+" 00:00:00", to+" 23:59:59").
		Order("created_at DESC").
		Find(&result).Error

	return result, err
}

func (s SaleService) GetReportSummary() (map[string]interface{}, error) {
	data, err := GetAllItemOut()
	if err != nil {
		return nil, err
	}

	var total float64
	for _, v := range data {
		total += float64(v.Qty) * v.Price
	}

	return map[string]interface{}{
		"total_transaksi": len(data),
		"total_omzet":     total,
		"data":            data,
	}, nil
}

func (s SaleService) GetReports() ([]ItemOut, error) {
	return GetAllItemOut()
}
