package repository

import (
	"context"
	"fmt"

	"latihan-fiber/app/model"
)

type NotificationRepository interface {
	WithTx(tx DBTX) NotificationRepository
	// Claim mencatat notifikasi untuk sebuah event. 
	Claim(ctx context.Context, n model.Notification) (bool, error)
	FindByUser(ctx context.Context, userID int) ([]model.Notification, error)
}

type notificationPostgresRepository struct{ db DBTX }

func NewNotificationRepository(db DBTX) NotificationRepository {
	return &notificationPostgresRepository{db: db}
}

func (r *notificationPostgresRepository) WithTx(tx DBTX) NotificationRepository {
	return &notificationPostgresRepository{db: tx}
}

func (r *notificationPostgresRepository) Claim(ctx context.Context, n model.Notification) (bool, error) {
	tag, err := r.db.Exec(ctx,
		`INSERT INTO notifications (outbox_id, user_id, channel, subject, body)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (outbox_id) DO NOTHING`,
		n.OutboxID, n.UserID, n.Channel, n.Subject, n.Body)
	if err != nil {
		return false, fmt.Errorf("mencatat notifikasi: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

func (r *notificationPostgresRepository) FindByUser(ctx context.Context, userID int) ([]model.Notification, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, outbox_id, user_id, channel, subject, body, created_at
		 FROM notifications WHERE user_id = $1 ORDER BY id DESC LIMIT 100`, userID)
	if err != nil {
		return nil, fmt.Errorf("membaca notifikasi: %w", err)
	}
	defer rows.Close()

	result := []model.Notification{}
	for rows.Next() {
		var n model.Notification
		if err := rows.Scan(&n.ID, &n.OutboxID, &n.UserID, &n.Channel,
			&n.Subject, &n.Body, &n.CreatedAt); err != nil {
			return nil, fmt.Errorf("membaca baris notifikasi: %w", err)
		}
		result = append(result, n)
	}
	return result, rows.Err()
}
