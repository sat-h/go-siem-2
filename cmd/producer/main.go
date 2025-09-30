package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/sat-h/go-siem/internal/logger"
	"github.com/sat-h/go-siem/internal/models"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

const serviceName = "producer"

func init() {
	_ = godotenv.Load("./deployments/.env")
}

func main() {

	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "%s error: %v\n", serviceName, err)
		os.Exit(1)
	}
}

func run() error {
	log, err := logger.New()
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	defer func() {
		_ = log.Sync()
	}()

	log = log.With(zap.String("service", serviceName))
	log.Info("starting")

	brokers := strings.Split(getenv("KAFKA_BROKERS", "localhost:9092"), ",")
	topic := getenv("KAFKA_TOPIC", "raw-logs")

	w := NewKafkaMessageWriter(brokers, topic)

	defer func() {
		if err := w.Close(); err != nil {
			log.Error("failed to close writer", zap.Error(err))
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(time.Second / 100)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info("shutdown")
			return nil
		case <-ticker.C:
			e := buildLoginEvent()
			_ = produceOnce(ctx, w, log, e)
		}
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func produceOnce(ctx context.Context, w MessageWriter, log *zap.Logger, e models.Event) error {

	data, err := json.Marshal(e)
	if err != nil {
		log.Error("failed to marshal event", zap.Error(err))
		return err
	}
	if err := w.WriteMessages(ctx, kafka.Message{Value: data}); err != nil {
		log.Error("failed to write message", zap.Error(err))
		return err
	}
	return nil
}

func buildLoginEvent() models.Event {
	return models.Event{
		ID:     uuid.New(),
		TS:     time.Now().UTC(),
		User:   "someone",
		Action: "login",
		Status: "success",
		IP:     "12.12.12.12",
	}
}
