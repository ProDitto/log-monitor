package kafka

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"github.com/segmentio/kafka-go"
)

type MessageHandler func(ctx context.Context, msg kafka.Message) error

type Consumer struct {
	reader  *kafka.Reader
	handler MessageHandler
	wg      sync.WaitGroup
	cancel  context.CancelFunc
}

func NewConsumer(brokers, topic, groupID string) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: strings.Split(brokers, ","),
		GroupID: groupID,
		Topic:   topic,
	})
	return &Consumer{reader: r}
}

func (c *Consumer) Start(ctx context.Context, handler MessageHandler) {
	ctx, c.cancel = context.WithCancel(ctx)
	c.handler = handler
	c.wg.Add(1)
	go c.run()
	slog.Info("Kafka consumer started")
}

func (c *Consumer) run() {
	defer c.wg.Done()
	for {
		msg, err := c.reader.FetchMessage(context.Background())
		if err != nil {
			select {
			case <-c.reader.Context().Done():
				slog.Info("Kafka consumer reader context done, stopping.")
				return
			default:
				slog.Error("failed to fetch message from Kafka", "error", err)
				continue
			}
		}

		if err := c.handler(context.Background(), msg); err != nil {
			slog.Error("failed to handle kafka message", "error", err, "topic", m.Topic, "partition", m.Partition, "offset", m.Offset)
			// In a real system, you'd have a DLQ or retry mechanism here.
		} else {
			// Commit message only if processing was successful
			if err := c.reader.CommitMessages(context.Background(), msg); err != nil {
				slog.Error("failed to commit message", "error", err)
			}
		}
	}
}

func (c *Consumer) Close() {
	slog.Info("Closing Kafka consumer")
	if c.cancel != nil {
		c.cancel()
	}
	if err := c.reader.Close(); err != nil {
		slog.Error("failed to close kafka reader", "error", err)
	}
	c.wg.Wait()
	slog.Info("Kafka consumer closed")
}

