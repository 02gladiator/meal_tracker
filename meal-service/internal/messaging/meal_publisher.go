package messaging

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"

	"meal-tracker/meal-service/internal/event"
)

type MealPublisher interface {
	PublishMealCreated(ctx context.Context, payload event.MealCreated) error
	PublishGoalUpdated(ctx context.Context, payload event.GoalUpdated) error
	PublishMealItemAdded(ctx context.Context, payload event.MealItemAdded) error
	Close() error
}

type NoopMealPublisher struct{}

func NewNoopMealPublisher() *NoopMealPublisher {
	return &NoopMealPublisher{}
}

func (p *NoopMealPublisher) PublishMealCreated(_ context.Context, _ event.MealCreated) error {
	return nil
}

func (p *NoopMealPublisher) PublishGoalUpdated(_ context.Context, _ event.GoalUpdated) error {
	return nil
}

func (p *NoopMealPublisher) PublishMealItemAdded(_ context.Context, _ event.MealItemAdded) error {
	return nil
}

func (p *NoopMealPublisher) Close() error {
	return nil
}

type KafkaMealPublisher struct {
	writer *kafka.Writer
}

func NewKafkaMealPublisher(broker string, topic string) *KafkaMealPublisher {
	return &KafkaMealPublisher{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(broker),
			Topic:        topic,
			RequiredAcks: kafka.RequireOne,
			Balancer:     &kafka.LeastBytes{},
			Async:        false,
		},
	}
}

func (p *KafkaMealPublisher) PublishMealCreated(ctx context.Context, payload event.MealCreated) error {
	return p.publish(ctx, payload)
}

func (p *KafkaMealPublisher) PublishGoalUpdated(ctx context.Context, payload event.GoalUpdated) error {
	return p.publish(ctx, payload)
}

func (p *KafkaMealPublisher) PublishMealItemAdded(ctx context.Context, payload event.MealItemAdded) error {
	return p.publish(ctx, payload)
}

func (p *KafkaMealPublisher) publish(ctx context.Context, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(time.Now().UTC().Format(time.RFC3339Nano)),
		Value: body,
		Time:  time.Now().UTC(),
	})
}

func (p *KafkaMealPublisher) Close() error {
	if p.writer == nil {
		return nil
	}

	if err := p.writer.Close(); err != nil {
		log.Printf("kafka writer close error: %v", err)
		return err
	}

	return nil
}
