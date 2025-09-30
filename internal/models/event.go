package models

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID     uuid.UUID `json:"id"`
	TS     time.Time `json:"ts"`
	User   string    `json:"user"`
	Action string    `json:"action"`
	Status string    `json:"status"`
	IP     string    `json:"ip"`
}
