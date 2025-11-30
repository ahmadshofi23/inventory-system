package inventory

type InventoryService struct{}

func (s InventoryService) AddNewItem(name string, stock int) error {
	item := Item{Name: name, Stock: stock}
	return CreateItem(&item)
}

func (s InventoryService) AddItemIn(itemID uint, qty int, note string) error {
	data := ItemIn{
		ItemID: itemID,
		Qty:    qty,
		Note:   note,
	}
	return AddItemIn(&data)
}

func (s InventoryService) GetReports() ([]ItemIn, error) {
	return GetAllItemIn()
}
