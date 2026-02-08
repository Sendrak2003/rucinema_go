package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type Event struct {
	Type      string                 `json:"type"`
	EntityID  string                 `json:"entity_id"`
	UserID    string                 `json:"user_id,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

type EventHandler func(ctx context.Context, event *Event) error

type PubSubRepository interface {
	Publish(ctx context.Context, channel string, event *Event) error
	PublishJSON(ctx context.Context, channel string, data interface{}) error
	Subscribe(ctx context.Context, handler EventHandler, channels ...string) error
	SubscribePattern(ctx context.Context, handler EventHandler, pattern string) error
	Unsubscribe(ctx context.Context, channels ...string) error
}

type pubSubRepository struct {
	client *Client
}

func NewPubSubRepository(client *Client) PubSubRepository {
	return &pubSubRepository{
		client: client,
	}
}

func (r *pubSubRepository) Publish(ctx context.Context, channel string, event *Event) error {
	if channel == "" {
		return fmt.Errorf("channel cannot be empty")
	}
	if event == nil {
		return fmt.Errorf("event cannot be nil")
	}

	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	if err := r.client.client.Publish(ctx, channel, data).Err(); err != nil {
		return fmt.Errorf("failed to publish event to channel %s: %w", channel, err)
	}

	return nil
}

func (r *pubSubRepository) PublishJSON(ctx context.Context, channel string, data interface{}) error {
	if channel == "" {
		return fmt.Errorf("channel cannot be empty")
	}
	if data == nil {
		return fmt.Errorf("data cannot be nil")
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	if err := r.client.client.Publish(ctx, channel, jsonData).Err(); err != nil {
		return fmt.Errorf("failed to publish data to channel %s: %w", channel, err)
	}

	return nil
}

func (r *pubSubRepository) Subscribe(ctx context.Context, handler EventHandler, channels ...string) error {
	if len(channels) == 0 {
		return fmt.Errorf("at least one channel must be specified")
	}
	if handler == nil {
		return fmt.Errorf("handler cannot be nil")
	}

	pubsub := r.client.client.Subscribe(ctx, channels...)
	defer pubsub.Close()

	_, err := pubsub.Receive(ctx)
	if err != nil {
		return fmt.Errorf("failed to subscribe to channels: %w", err)
	}

	ch := pubsub.Channel()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg := <-ch:
			if msg == nil {
				continue
			}

			var event Event
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				continue
			}

			go func(e Event) {
				if err := handler(ctx, &e); err != nil {
				}
			}(event)
		}
	}
}

func (r *pubSubRepository) SubscribePattern(ctx context.Context, handler EventHandler, pattern string) error {
	if pattern == "" {
		return fmt.Errorf("pattern cannot be empty")
	}
	if handler == nil {
		return fmt.Errorf("handler cannot be nil")
	}

	pubsub := r.client.client.PSubscribe(ctx, pattern)
	defer pubsub.Close()

	_, err := pubsub.Receive(ctx)
	if err != nil {
		return fmt.Errorf("failed to subscribe to pattern %s: %w", pattern, err)
	}

	ch := pubsub.Channel()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg := <-ch:
			if msg == nil {
				continue
			}

			var event Event
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				continue
			}

			go func(e Event) {
				if err := handler(ctx, &e); err != nil {
				}
			}(event)
		}
	}
}

func (r *pubSubRepository) Unsubscribe(ctx context.Context, channels ...string) error {
	if len(channels) == 0 {
		return fmt.Errorf("at least one channel must be specified")
	}

	pubsub := r.client.client.Subscribe(ctx, channels...)
	defer pubsub.Close()

	if err := pubsub.Unsubscribe(ctx, channels...); err != nil {
		return fmt.Errorf("failed to unsubscribe from channels: %w", err)
	}

	return nil
}
