package armada

import "time"

type Armada struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:100" json:"name"`
	Plate     string    `gorm:"size:50" json:"plate"`
	Type      string    `gorm:"size:50" json:"type"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ArmadaCost struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ArmadaID  uint      `json:"armada_id"`
	Category  string    `gorm:"size:50" json:"category"`
	Amount    float64   `json:"amount"`
	Note      string    `gorm:"size:255" json:"note"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Armada Armada `json:"armada" gorm:"foreignKey:ArmadaID"`
}
