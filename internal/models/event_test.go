package models

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestEvent_JSONRoundtrip(t *testing.T) {
	// Create a test event
	original := Event{
		ID:     uuid.New(),
		TS:     time.Now().UTC(),
		User:   "john.doe",
		Action: "login",
		Status: "success",
		IP:     "192.168.1.100",
	}

	// Marshal to JSON
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("failed to marshal event: %v", err)
	}

	// Unmarshal back to Event
	var unmarshaled Event
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("failed to unmarshal event: %v", err)
	}

	// Verify all fields match
	if original.ID != unmarshaled.ID {
		t.Errorf("ID mismatch: got %v, want %v", unmarshaled.ID, original.ID)
	}
	if !original.TS.Equal(unmarshaled.TS) {
		t.Errorf("TS mismatch: got %v, want %v", unmarshaled.TS, original.TS)
	}
	if original.User != unmarshaled.User {
		t.Errorf("User mismatch: got %v, want %v", unmarshaled.User, original.User)
	}
	if original.Action != unmarshaled.Action {
		t.Errorf("Action mismatch: got %v, want %v", unmarshaled.Action, original.Action)
	}
	if original.Status != unmarshaled.Status {
		t.Errorf("Status mismatch: got %v, want %v", unmarshaled.Status, original.Status)
	}
	if original.IP != unmarshaled.IP {
		t.Errorf("IP mismatch: got %v, want %v", unmarshaled.IP, original.IP)
	}
}
