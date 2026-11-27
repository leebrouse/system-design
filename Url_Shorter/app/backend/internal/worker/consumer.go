package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/segmentio/kafka-go"

	"shortlink/internal/analytics"
	"shortlink/internal/events"
)

type Consumer struct {
	reader    *kafka.Reader
	dlq       *kafka.Writer
	processor *analytics.Processor
	logger    *slog.Logger
	brokers   []string
	ready     atomic.Bool
}

func NewConsumer(brokers []string, topic, dlqTopic, groupID string, processor *analytics.Processor, logger *slog.Logger) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:     brokers,
			GroupID:     groupID,
			Topic:       topic,
			MinBytes:    1,
			MaxBytes:    10 << 20,
			MaxWait:     500 * time.Millisecond,
			StartOffset: kafka.FirstOffset,
		}),
		dlq: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        dlqTopic,
			Balancer:     &kafka.Hash{},
			RequiredAcks: kafka.RequireOne,
		},
		processor: processor,
		logger:    logger,
		brokers:   brokers,
	}
}

func (c *Consumer) Ready() bool {
	return c.ready.Load()
}

func (c *Consumer) Run(ctx context.Context) error {
	if err := c.waitForKafka(ctx); err != nil {
		return err
	}
	c.ready.Store(true)
	defer c.ready.Store(false)
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch kafka message: %w", err)
		}
		if err := c.handleMessage(ctx, message); err != nil {
			return fmt.Errorf("handle kafka message partition=%d offset=%d: %w", message.Partition, message.Offset, err)
		}
		if err := c.reader.CommitMessages(ctx, message); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("commit kafka message: %w", err)
		}
	}
}

func (c *Consumer) Close() error {
	readerErr := c.reader.Close()
	dlqErr := c.dlq.Close()
	if readerErr != nil {
		return readerErr
	}
	return dlqErr
}

func (c *Consumer) handleMessage(ctx context.Context, message kafka.Message) error {
	var event events.ClickEvent
	if err := json.Unmarshal(message.Value, &event); err != nil {
		return c.sendToDLQ(ctx, message, err)
	}
	if err := c.processWithRetry(ctx, event); err != nil {
		return c.sendToDLQ(ctx, message, err)
	}
	return nil
}

func (c *Consumer) processWithRetry(ctx context.Context, event events.ClickEvent) error {
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		if err := c.processor.Process(ctx, event); err != nil {
			lastErr = err
			timer := time.NewTimer(time.Duration(attempt) * 150 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
			continue
		}
		return nil
	}
	return fmt.Errorf("process click event after retries: %w", lastErr)
}

func (c *Consumer) sendToDLQ(ctx context.Context, message kafka.Message, cause error) error {
	writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err := c.dlq.WriteMessages(writeCtx, kafka.Message{
		Key:   message.Key,
		Value: message.Value,
		Headers: []kafka.Header{
			{Key: "error", Value: []byte(cause.Error())},
		},
	})
	if err != nil {
		return fmt.Errorf("send message to dead-letter topic: %w", err)
	}
	return nil
}

func (c *Consumer) waitForKafka(ctx context.Context) error {
	lastErr := errors.New("no kafka brokers configured")
	for _, broker := range c.brokers {
		conn, err := kafka.DialContext(ctx, "tcp", broker)
		if err != nil {
			lastErr = err
			continue
		}
		_ = conn.Close()
		return nil
	}
	return fmt.Errorf("kafka is not reachable: %w", lastErr)
}
