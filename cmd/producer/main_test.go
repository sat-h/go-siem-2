package main

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/sat-h/go-siem/internal/models"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type mockWriter struct {
	msgs   []kafka.Message
	err    error
	closed bool
}

func (w *mockWriter) WriteMessages(_ context.Context, msgs ...kafka.Message) error {
	w.msgs = append(w.msgs, msgs...)
	return w.err
}

func (w *mockWriter) Close() error {
	w.closed = true
	return nil
}

func TestProduceOnce(t *testing.T) {
	tests := []struct {
		name      string
		writerErr error
		wantErr   bool
	}{
		{
			name:      "success",
			writerErr: nil,
			wantErr:   false,
		}, {
			name:      "writer error",
			writerErr: errors.New("write failed"),
			wantErr:   true,
		},
	}
	for _, tc := range tests {
		//tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			w := &mockWriter{err: tc.writerErr}
			log := zap.NewNop()
			ctx := context.Background()
			e := buildMockEvent()
			err := produceOnce(ctx, w, log, e)

			if tc.wantErr {
				if err == nil || !errors.Is(err, tc.writerErr) {
					t.Fatalf("produceOnce() error = %v; want %v", err, tc.writerErr)
				}
			} else {
				if err != nil {
					t.Fatalf("produceOnce() error = %v; want nil", err)
				}
			}

			if len(w.msgs) != 1 {
				t.Fatalf("expected 1 message written, got %d", len(w.msgs))
			}

			if !tc.wantErr {
				var gotEvent models.Event
				if uErr := json.Unmarshal(w.msgs[0].Value, &gotEvent); uErr != nil {
					t.Fatalf("failed to unmarshal message value: %v", uErr)
				}
				if !reflect.DeepEqual(gotEvent, e) {
					t.Fatalf("unexpected event:\n got: %+v\nwant: %+v", gotEvent, e)
				}
			}

		})
	}
}

func buildMockEvent() models.Event {
	return models.Event{
		User: "someone",
	}
}
