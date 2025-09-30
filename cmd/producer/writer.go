package main

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"
)

type MessageWriter interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

func NewKafkaMessageWriter(brokers []string, topic string) MessageWriter {
	return &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  topic,
		Balancer:               &kafka.LeastBytes{},
		RequiredAcks:           -1, // acks=all
		BatchTimeout:           10 * time.Millisecond,
		BatchSize:              100,          // ~100 EPS
		Async:                  false,        // surface errors
		Compression:            kafka.Snappy, // light compression
		MaxAttempts:            3,
		AllowAutoTopicCreation: true, // convenient for MVP
	}
}
