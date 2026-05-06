package service

import (
	"context"
	"log"
	"meal-tracker/meal-service/internal/dto"
	"meal-tracker/meal-service/internal/event"
	"meal-tracker/meal-service/internal/messaging"
	"meal-tracker/meal-service/internal/model"
	"meal-tracker/meal-service/internal/repository"
	"time"
)

type GoalService struct {
	repo      *repository.GoalRepository
	publisher messaging.MealPublisher
}

func NewGoalService(repo *repository.GoalRepository, publisher messaging.MealPublisher) *GoalService {
	return &GoalService{repo: repo, publisher: publisher}
}

func (s *GoalService) Set(userID int64, req dto.SetGoalRequest) (*model.NutritionGoal, error) {

	if req.DailyCalories <= 0 || req.DailyProtein <= 0 || req.DailyFat <= 0 || req.DailyCarbs <= 0 {
		return nil, ErrInvalidGoal
	}

	goal := &model.NutritionGoal{
		UserID:        userID,
		DailyCalories: req.DailyCalories,
		DailyProtein:  req.DailyProtein,
		DailyFat:      req.DailyFat,
		DailyCarbs:    req.DailyCarbs,
	}

	err := s.repo.Upsert(goal)
	if err != nil {
		return nil, err
	}

	if s.publisher != nil {
		msg := event.GoalUpdated{
			EventType:     "goal_updated",
			UserID:        goal.UserID,
			DailyCalories: goal.DailyCalories,
			DailyProtein:  goal.DailyProtein,
			DailyFat:      goal.DailyFat,
			DailyCarbs:    goal.DailyCarbs,
			UpdatedAt:     time.Now().UTC().Format(time.RFC3339),
		}

		if err := s.publisher.PublishGoalUpdated(context.Background(), msg); err != nil {
			log.Printf("publish goal_updated failed: %v", err)
		}
	}

	return goal, nil
}

func (s *GoalService) Get(userID int64) (*model.NutritionGoal, error) {
	return s.repo.GetByUserID(userID)
}
