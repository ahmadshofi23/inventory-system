package auth

import (
	"inventory-system/configs"

	"gorm.io/gorm"
)

type AuthRepository interface {
	Create(user *User) error
	FindByUsername(username string) (*User, error)
}

type authRepository struct {
	db *gorm.DB
}

func NewAuthRepository() AuthRepository {
	return &authRepository{db: configs.DB}
}

func (r *authRepository) Create(user *User) error {
	return r.db.Create(user).Error
}

func (r *authRepository) FindByUsername(username string) (*User, error) {
	var user User
	err := r.db.Where("username = ?", username).First(&user).Error
	return &user, err
}
