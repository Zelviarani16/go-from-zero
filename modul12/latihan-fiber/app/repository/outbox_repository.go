package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"latihan-fiber/app/model"
)

// OutboxRepository menulis event ke tabel outbox. 
type OutboxRepository interface {
	WithTx(tx DBTX) OutboxRepository
	Insert(ctx context.Context, eventType string, event any) error
	FetchPending(ctx context.Context, limit int) ([]model.OutboxEntry, error)
	MarkRelayed(ctx context.Context, id int64) error
	Counts(ctx context.Context) (pending, relayed int, err error)
}

type outboxPostgresRepository struct{ db DBTX }

func NewOutboxRepository(db DBTX) OutboxRepository {
	return &outboxPostgresRepository{db: db}
}

func (r *outboxPostgresRepository) WithTx(tx DBTX) OutboxRepository {
	return &outboxPostgresRepository{db: tx}
}

func (r *outboxPostgresRepository) Insert(ctx context.Context, eventType string, event any) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("menyusun payload outbox: %w", err)
	}
	if _, err := r.db.Exec(ctx,
		"INSERT INTO outbox (event_type, payload) VALUES ($1, $2)", eventType, payload); err != nil {
		return fmt.Errorf("menulis outbox: %w", err)
	}
	return nil
}

func (r *outboxPostgresRepository) FetchPending(ctx context.Context, limit int) ([]model.OutboxEntry, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, event_type, payload, created_at FROM outbox
		 WHERE relayed_at IS NULL ORDER BY id LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("membaca outbox: %w", err)
	}
	defer rows.Close()

	result := []model.OutboxEntry{}
	for rows.Next() {
		var e model.OutboxEntry
		if err := rows.Scan(&e.ID, &e.EventType, &e.Payload, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("membaca baris outbox: %w", err)
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

func (r *outboxPostgresRepository) MarkRelayed(ctx context.Context, id int64) error {
	if _, err := r.db.Exec(ctx,
		"UPDATE outbox SET relayed_at = NOW() WHERE id = $1 AND relayed_at IS NULL", id); err != nil {
		return fmt.Errorf("menandai outbox: %w", err)
	}
	return nil
}

func (r *outboxPostgresRepository) Counts(ctx context.Context) (int, int, error) {
	var pending, relayed int
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FILTER (WHERE relayed_at IS NULL),
		        COUNT(*) FILTER (WHERE relayed_at IS NOT NULL)
		 FROM outbox`).Scan(&pending, &relayed)
	if err != nil {
		return 0, 0, fmt.Errorf("menghitung outbox: %w", err)
	}
	return pending, relayed, nil
}
