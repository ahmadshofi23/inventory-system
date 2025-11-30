package sale

import "time"

type ItemOut struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ItemID    uint      `json:"item_id"`
	Qty       int       `json:"qty"`
	Price     float64   `json:"price"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}
