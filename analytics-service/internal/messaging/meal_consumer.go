package messaging

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"

	"meal-tracker/analytics-service/internal/event"
	"meal-tracker/analytics-service/internal/service"
)

type MealConsumer struct {
	reader *kafka.Reader
	svc    *service.AnalyticsService
}

type eventEnvelope struct {
	EventType string `json:"event_type"`
}

func NewMealConsumer(broker string, topic string, groupID string, svc *service.AnalyticsService) *MealConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{broker},
		GroupID:  groupID,
		Topic:    topic,
		MinBytes: 1,
		MaxBytes: 10e6,
	})

	return &MealConsumer{
		reader: reader,
		svc:    svc,
	}
}

func (c *MealConsumer) Start(ctx context.Context) {
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}

			log.Printf("kafka read error: %v", err)
			continue
		}

		var envelope eventEnvelope
		if err := json.Unmarshal(msg.Value, &envelope); err != nil {
			log.Printf("kafka event unmarshal error: %v", err)
			continue
		}

		switch envelope.EventType {
		case "meal_created":
			var evt event.MealCreated
			if err := json.Unmarshal(msg.Value, &evt); err != nil {
				log.Printf("kafka meal_created unmarshal error: %v", err)
				continue
			}
			c.svc.RecordMealCreated(evt)
			log.Printf("meal_created consumed: meal_id=%d user_id=%d", evt.MealID, evt.UserID)
		case "goal_updated":
			var evt event.GoalUpdated
			if err := json.Unmarshal(msg.Value, &evt); err != nil {
				log.Printf("kafka goal_updated unmarshal error: %v", err)
				continue
			}
			c.svc.RecordGoalUpdated(evt)
			log.Printf("goal_updated consumed: user_id=%d", evt.UserID)
		case "meal_item_added":
			var evt event.MealItemAdded
			if err := json.Unmarshal(msg.Value, &evt); err != nil {
				log.Printf("kafka meal_item_added unmarshal error: %v", err)
				continue
			}
			c.svc.RecordMealItemAdded(evt)
			log.Printf("meal_item_added consumed: item_id=%d user_id=%d", evt.ItemID, evt.UserID)
		default:
			log.Printf("unknown event type skipped: %s", envelope.EventType)
		}
	}
}

func (c *MealConsumer) Close() error {
	if c.reader == nil {
		return nil
	}
	return c.reader.Close()
}
