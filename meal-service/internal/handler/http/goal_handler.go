package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"meal-tracker/meal-service/internal/dto"
	"meal-tracker/meal-service/internal/service"
)

type GoalHandler struct {
	service *service.GoalService
}

func NewGoalHandler(service *service.GoalService) *GoalHandler {
	return &GoalHandler{service: service}
}

func (h *GoalHandler) Set(c *gin.Context) {

	userID := c.GetInt64("user_id")

	var req dto.SetGoalRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	goal, err := h.service.Set(userID, req)
	if err != nil {
		switch err {
		case service.ErrInvalidGoal:
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, goal)
}

func (h *GoalHandler) Get(c *gin.Context) {

	userID := c.GetInt64("user_id")

	goal, err := h.service.Get(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "goal not found",
		})
		return
	}

	c.JSON(http.StatusOK, goal)
}
