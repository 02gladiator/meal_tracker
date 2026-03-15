package http

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.Engine, handler *ProductHandler) {
	products := router.Group("/products")
	products.POST("", handler.Create)
	products.GET("/:id", handler.GetByID)
	products.GET("/search", handler.Search)
}
