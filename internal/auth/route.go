package auth

import "github.com/gin-gonic/gin"

func AuthRoutes(r *gin.RouterGroup) {
	repo := NewAuthRepository()
	service := NewAuthService(repo)
	handler := NewAuthHandler(service)

	r.POST("/register", handler.Register) // hanya admin nanti
	r.POST("/login", handler.Login)
}
