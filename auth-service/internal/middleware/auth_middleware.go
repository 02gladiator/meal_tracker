package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"meal-tracker/auth-service/internal/utils"
)

func AuthMiddleware(secret string) gin.HandlerFunc {

	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "missing token",
			})

			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		userID, err := utils.ParseToken(tokenString, secret)

		if err != nil {

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token",
			})

			c.Abort()
			return
		}

		c.Set("user_id", userID)

		c.Next()
	}
}
