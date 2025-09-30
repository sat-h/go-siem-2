package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/sat-h/go-siem/internal/db"
	"github.com/sat-h/go-siem/internal/logger"
	"github.com/sat-h/go-siem/internal/models"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

const serviceName = "ingestor"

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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dsn := os.Getenv("POSTGRES_DSN")

	pool, err := pgxpool.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	dbHandler := &db.Store{Pool: pool}

	r := newKafkaMessageReader([]string{os.Getenv("KAFKA_BROKERS")}, os.Getenv("KAFKA_TOPIC"), "ingestor-group")
	for {
		select {
		case <-ctx.Done():
			log.Info("shutting down")
			return nil
		default:
			m, _ := r.ReadMessage(ctx)
			var e models.Event
			err := json.Unmarshal(m.Value, &e)
			if err != nil {
				log.Error("failed to unmarshal message", zap.Error(err))
				continue
			}
			err = dbHandler.InsertEvent(ctx, e)
			if err != nil {
				log.Error("failed to insert event", zap.Error(err))
				continue
			}
		}
	}
}

func newKafkaMessageReader(brokers []string, topic, groupID string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		Topic:   topic,
		GroupID: groupID,
	})
}
