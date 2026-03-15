package http

import (
	"github.com/gin-gonic/gin"

	"meal-tracker/gateway-service/internal/proxy"
)

func RegisterRoutes(
	router *gin.Engine,
	authURL string,
	catalogURL string,
	mealURL string,
	analyticsURL string,
) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "gateway ok",
		})
	})

	authProxy := proxy.NewReverseProxy(authURL)
	catalogProxy := proxy.NewReverseProxy(catalogURL)
	mealProxy := proxy.NewReverseProxy(mealURL)
	analyticsProxy := proxy.NewReverseProxy(analyticsURL)

	router.Any("/auth", authProxy)
	router.Any("/auth/*path", authProxy)

	router.Any("/products", catalogProxy)
	router.Any("/products/*path", catalogProxy)

	router.Any("/meals", mealProxy)
	router.Any("/meals/*path", mealProxy)

	router.Any("/goals", mealProxy)
	router.Any("/goals/", mealProxy)

	router.Any("/summary", mealProxy)
	router.Any("/summary/*path", mealProxy)

	router.Any("/analytics", analyticsProxy)
	router.Any("/analytics/*path", analyticsProxy)
}
