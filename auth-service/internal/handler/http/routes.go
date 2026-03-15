package http

import (
	"meal-tracker/auth-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, handler *AuthHandler, secret string) {

	auth := router.Group("/auth")

	auth.POST("/register", handler.Register)
	auth.POST("/login", handler.Login)

	protected := auth.Group("")
	protected.Use(middleware.AuthMiddleware(secret))

	protected.GET("/me", handler.Me)
}
