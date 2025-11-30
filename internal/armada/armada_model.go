package armada

import "time"

type Armada struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	Plate     string    `json:"plate"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

type ArmadaCost struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ArmadaID  uint      `json:"armada_id"`
	Category  string    `json:"category"`
	Amount    float64   `json:"amount"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`

	Armada Armada `json:"armada" gorm:"foreignKey:ArmadaID"`
}
