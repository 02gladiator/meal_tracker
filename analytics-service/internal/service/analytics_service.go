package service

import (
	"math"
	"meal-tracker/analytics-service/internal/client"
	"meal-tracker/analytics-service/internal/dto"
	"meal-tracker/analytics-service/internal/event"
	"sync"
)

type AnalyticsService struct {
	mealClient         *client.MealClient
	mu                 sync.RWMutex
	eventsConsumed     int64
	mealCreatedCount   int64
	goalUpdatedCount   int64
	mealItemAddedCount int64
	lastMealCreated    *event.MealCreated
	lastGoalUpdated    *event.GoalUpdated
	lastMealItemAdded  *event.MealItemAdded
}

func NewAnalyticsService(mealClient *client.MealClient) *AnalyticsService {
	return &AnalyticsService{mealClient: mealClient}
}

func (s *AnalyticsService) RecordMealCreated(evt event.MealCreated) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.eventsConsumed++
	s.mealCreatedCount++
	copied := evt
	s.lastMealCreated = &copied
}

func (s *AnalyticsService) RecordGoalUpdated(evt event.GoalUpdated) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.eventsConsumed++
	s.goalUpdatedCount++
	copied := evt
	s.lastGoalUpdated = &copied
}

func (s *AnalyticsService) RecordMealItemAdded(evt event.MealItemAdded) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.eventsConsumed++
	s.mealItemAddedCount++
	copied := evt
	s.lastMealItemAdded = &copied
}

func (s *AnalyticsService) GetEventStatus() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	resp := map[string]interface{}{
		"events_consumed_total":    s.eventsConsumed,
		"meal_created_consumed":    s.mealCreatedCount,
		"goal_updated_consumed":    s.goalUpdatedCount,
		"meal_item_added_consumed": s.mealItemAddedCount,
	}

	if s.lastMealCreated != nil {
		resp["last_meal_created"] = s.lastMealCreated
	}

	if s.lastGoalUpdated != nil {
		resp["last_goal_updated"] = s.lastGoalUpdated
	}

	if s.lastMealItemAdded != nil {
		resp["last_meal_item_added"] = s.lastMealItemAdded
	}

	return resp
}

func (s *AnalyticsService) GetRawDailySummary(date string, authHeader string) (interface{}, error) {
	return s.mealClient.GetDailySummary(date, authHeader)
}

func (s *AnalyticsService) GetDailyAnalytics(date string, authHeader string) (*dto.AnalyticsResponse, error) {

	summary, err := s.mealClient.GetDailySummary(date, authHeader)
	if err != nil {
		return nil, err
	}

	result := &dto.AnalyticsResponse{
		Date:      summary.Date,
		Actual:    summary.Actual,
		Goal:      summary.Goal,
		Remaining: summary.Remaining,
	}

	if summary.Goal != nil {

		progress := &dto.ProgressPercent{
			Calories: percent(summary.Actual.Calories, summary.Goal.Calories),
			Protein:  percent(summary.Actual.Protein, summary.Goal.Protein),
			Fat:      percent(summary.Actual.Fat, summary.Goal.Fat),
			Carbs:    percent(summary.Actual.Carbs, summary.Goal.Carbs),
		}

		result.Progress = progress

		result.Recommendations = generateRecommendations(summary)
	}

	return result, nil
}

func percent(actual float64, goal float64) float64 {
	if goal == 0 {
		return 0
	}

	value := (actual / goal) * 100

	return round(value)
}

func generateRecommendations(summary *dto.MealSummaryResponse) []string {

	var rec []string

	if summary.Goal == nil {
		return rec
	}

	if summary.Actual.Protein < summary.Goal.Protein {
		rec = append(rec, "Недостаточно белка")
	}

	if summary.Actual.Calories < summary.Goal.Calories {
		rec = append(rec, "Цель по калориям еще не достигнута")
	}

	if summary.Actual.Calories > summary.Goal.Calories {
		rec = append(rec, "Превышена дневная норма калорий")
	}

	if summary.Actual.Fat > summary.Goal.Fat {
		rec = append(rec, "Слишком много жиров")
	}

	return rec
}

func round(v float64) float64 {
	return math.Round(v*10) / 10
}
