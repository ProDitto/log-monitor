package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"log-monitoring/internal/app"
	"log-monitoring/internal/domain"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type TailingBroker struct {
	client *redis.Client
}

func NewTailingBroker(client *redis.Client) *TailingBroker {
	return &TailingBroker{client: client}
}

var _ app.TailingPublisher = (*TailingBroker)(nil)
var _ app.TailingSubscriber = (*TailingBroker)(nil)

func (b *TailingBroker) getChannelName(tenantID uuid.UUID) string {
	return fmt.Sprintf("tailing:%s", tenantID.String())
}

// Publish sends a log to the tenant's Redis Pub/Sub channel.
func (b *TailingBroker) Publish(ctx context.Context, tenantID uuid.UUID, log *domain.Log) error {
	payload, err := json.Marshal(log)
	if err != nil {
		return fmt.Errorf("failed to marshal log for redis pubsub: %w", err)
	}

	channel := b.getChannelName(tenantID)
	return b.client.Publish(ctx, channel, payload).Err()
}

// Subscribe listens to a tenant's Redis Pub/Sub channel and forwards logs.
func (b *TailingBroker) Subscribe(ctx context.Context, tenantID uuid.UUID) (<-chan *domain.Log, error) {
	channelName := b.getChannelName(tenantID)
	pubsub := b.client.Subscribe(ctx, channelName)

	// Wait for subscription to be confirmed.
	_, err := pubsub.Receive(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to subscribe to redis channel %s: %w", channelName, err)
	}

	logChan := make(chan *domain.Log, 100) // Buffered channel

	go func() {
		defer pubsub.Close()
		defer close(logChan)

		redisChan := pubsub.Channel()

		for {
			select {
			case <-ctx.Done():
				slog.Info("Context cancelled, closing redis subscription", "channel", channelName)
				return
			case msg, ok := <-redisChan:
				if !ok {
					slog.Info("Redis pubsub channel closed", "channel", channelName)
					return
				}

				var logEntry domain.Log
				if err := json.Unmarshal([]byte(msg.Payload), &logEntry); err != nil {
					slog.Warn("Failed to unmarshal log from redis pubsub", "error", err, "channel", channelName)
					continue
				}
				logChan <- &logEntry
			}
		}
	}()

	return logChan, nil
}

