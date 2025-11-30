package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(req RegisterRequest) error
	Login(req LoginRequest) (string, error)
}

type authService struct {
	repo AuthRepository
}

func NewAuthService(repo AuthRepository) AuthService {
	return &authService{repo: repo}
}

func (s *authService) Register(req RegisterRequest) error {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 12)

	user := User{
		Name:     req.Name,
		Username: req.Username,
		Password: string(hashedPassword),
		Role:     req.Role,
	}

	return s.repo.Create(&user)
}

func (s *authService) Login(req LoginRequest) (string, error) {
	user, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		return "", errors.New("username tidak ditemukan")
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		return "", errors.New("password salah")
	}

	// Generate JWT
	claims := jwt.MapClaims{
		"id":       user.ID,
		"username": user.Username,
		"role":     user.Role,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}
