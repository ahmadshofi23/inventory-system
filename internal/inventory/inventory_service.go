package inventory

import (
	"errors"
	"time"
)

type InventoryService struct{}

// Create new item
func (s InventoryService) AddNewItem(name string, stock int) error {
	if name == "" {
		return errors.New("nama barang wajib diisi")
	}
	if stock <= 0 {
		return errors.New("stock harus lebih besar dari 0")
	}

	item := Item{
		Name:      name,
		Stock:     stock,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return CreateItem(&item)
}

// Add item masuk (inbound)
func (s InventoryService) AddItemIn(itemID uint, qty int, note string) error {
	if qty <= 0 {
		return errors.New("qty harus lebih besar dari 0")
	}

	in := ItemIn{
		ItemID:    itemID,
		Qty:       qty,
		Note:      note,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return AddItemIn(&in)
}

// Report ItemIn
func (s InventoryService) GetReports() ([]ItemIn, error) {
	return GetAllItemIn()
}
