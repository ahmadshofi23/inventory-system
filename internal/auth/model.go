package auth

import "time"

type User struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Name      string `gorm:"size:50" json:"name"`
	Username  string `gorm:"uniqueIndex;size:50" json:"username"`
	Password  string `json:"-"`                   // jangan expose password
	Role      string `gorm:"size:20" json:"role"` // admin / staff
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (User) TableName() string {
	return "users"
}
