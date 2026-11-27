package events

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/segmentio/kafka-go"
)

type KafkaPublisher struct {
	writer  *kafka.Writer
	queue   chan ClickEvent
	logger  *slog.Logger
	dropped atomic.Uint64
}

func NewKafkaPublisher(brokers []string, topic string, queueSize int, logger *slog.Logger) *KafkaPublisher {
	if queueSize < 1 {
		queueSize = 1
	}
	return &KafkaPublisher{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        topic,
			Balancer:     &kafka.Hash{},
			RequiredAcks: kafka.RequireOne,
			BatchTimeout: 20 * time.Millisecond,
		},
		queue:  make(chan ClickEvent, queueSize),
		logger: logger,
	}
}

func (p *KafkaPublisher) Start(ctx context.Context) {
	go p.run(ctx)
}

func (p *KafkaPublisher) Enqueue(event ClickEvent) bool {
	select {
	case p.queue <- event:
		return true
	default:
		dropped := p.dropped.Add(1)
		if dropped == 1 || dropped%100 == 0 {
			p.logger.Warn("click event queue is full; dropping event", "dropped_total", dropped)
		}
		return false
	}
}

func (p *KafkaPublisher) Close() error {
	return p.writer.Close()
}

func (p *KafkaPublisher) run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-p.queue:
			p.publish(ctx, event)
		}
	}
}

func (p *KafkaPublisher) publish(parent context.Context, event ClickEvent) {
	payload, err := json.Marshal(event)
	if err != nil {
		p.logger.Error("marshal click event", "error", err)
		return
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	err = p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(event.Code),
		Value: payload,
		Time:  event.OccurredAt,
	})
	if err != nil {
		p.logger.Error("publish click event", "error", err, "code", event.Code)
	}
}
