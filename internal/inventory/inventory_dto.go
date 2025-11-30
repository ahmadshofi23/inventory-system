package inventory

type ItemRequest struct {
	Name  string `json:"name" binding:"required"`
	Stock int    `json:"stock" binding:"required,gt=0"`
}

type ItemInRequest struct {
	ItemID uint   `json:"item_id" binding:"required"`
	Qty    int    `json:"qty" binding:"required,gt=0"`
	Note   string `json:"note"`
}
