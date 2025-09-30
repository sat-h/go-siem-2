package db

import (
	"context"

	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/sat-h/go-siem/internal/models"
)

type Store struct {
	Pool *pgxpool.Pool
}

func (s *Store) InsertEvent(ctx context.Context, e models.Event) error {
	_, err := s.Pool.Exec(ctx,
		`INSERT INTO events (id, ts, "user", action, status, ip)
	VALUES ($1, $2, $3, $4, $5, $6)`,
		e.ID, e.TS, e.User, e.Action, e.Status, e.IP)
	return err
}
