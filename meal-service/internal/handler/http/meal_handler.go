package http

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"meal-tracker/meal-service/internal/dto"
	"meal-tracker/meal-service/internal/service"
)

type MealHandler struct {
	service *service.MealService
}

func NewMealHandler(service *service.MealService) *MealHandler {
	return &MealHandler{service: service}
}

func (h *MealHandler) Create(c *gin.Context) {

	userID := c.GetInt64("user_id")

	var req dto.CreateMealRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	meal, err := h.service.Create(userID, req)

	if err != nil {
		switch err {
		case service.ErrInvalidMealType:
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, meal)
}

func (h *MealHandler) AddItem(c *gin.Context) {

	mealIDParam := c.Param("id")

	var mealID int64
	fmt.Sscan(mealIDParam, &mealID)

	var req dto.AddMealItemRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	userID := c.GetInt64("user_id")
	item, err := h.service.AddItem(userID, mealID, req)

	if err != nil {
		switch err {
		case service.ErrInvalidGrams:
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case service.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case service.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *MealHandler) GetMeals(c *gin.Context) {

	userID := c.GetInt64("user_id")

	date := c.Query("date")

	if date == "" {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "date query parameter required",
		})

		return
	}

	meals, err := h.service.GetMeals(userID, date)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, meals)
}

func (h *MealHandler) GetDailySummary(c *gin.Context) {

	userID := c.GetInt64("user_id")

	date := c.Query("date")
	if date == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "date query parameter required",
		})
		return
	}

	summary, err := h.service.GetDailySummary(userID, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, summary)
}

func (h *MealHandler) DeleteItem(c *gin.Context) {

	userID := c.GetInt64("user_id")

	itemIDParam := c.Param("id")

	var itemID int64
	if _, err := fmt.Sscan(itemIDParam, &itemID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid item id",
		})
		return
	}

	err := h.service.DeleteItem(userID, itemID)
	if err != nil {
		switch err {
		case service.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case service.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "item deleted",
	})
}

func (h *MealHandler) DeleteMeal(c *gin.Context) {

	userID := c.GetInt64("user_id")

	mealIDParam := c.Param("id")

	var mealID int64
	if _, err := fmt.Sscan(mealIDParam, &mealID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid meal id",
		})
		return
	}

	err := h.service.DeleteMeal(userID, mealID)
	if err != nil {
		switch err {
		case service.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case service.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "meal deleted",
	})
}
