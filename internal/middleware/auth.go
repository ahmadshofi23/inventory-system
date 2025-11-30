package middleware

import (
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(role ...string) gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(401, gin.H{"error": "token diperlukan"})
			c.Abort()
			return
		}

		tokenString := strings.Split(authHeader, "Bearer ")
		if len(tokenString) != 2 {
			c.JSON(401, gin.H{"error": "format token salah"})
			c.Abort()
			return
		}

		token, err := jwt.Parse(tokenString[1], func(t *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil || !token.Valid {
			c.JSON(401, gin.H{"error": "token tidak valid"})
			c.Abort()
			return
		}

		claims := token.Claims.(jwt.MapClaims)
		userRole := claims["role"].(string)

		// cek role jika dibutuhkan
		if len(role) > 0 {
			allowed := false
			for _, r := range role {
				if r == userRole {
					allowed = true
				}
			}
			if !allowed {
				c.JSON(403, gin.H{"error": "akses ditolak"})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}
