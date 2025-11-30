package sale

type SaleService struct{}

func (s SaleService) CreateSale(itemID uint, qty int, note string) error {
	data := ItemOut{
		ItemID: itemID,
		Qty:    qty,
		Note:   note,
	}

	return AddItemOut(&data)
}

func (s SaleService) GetReports() ([]ItemOut, error) {
	return GetAllItemOut()
}
