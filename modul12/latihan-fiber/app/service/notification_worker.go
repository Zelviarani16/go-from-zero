package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"

	"latihan-fiber/app/model"
	"latihan-fiber/app/repository"
)

type Mailer interface {
	Send(ctx context.Context, msg Message) error
}

type LogMailer struct{ Logger *slog.Logger }

func (m LogMailer) Send(_ context.Context, msg Message) error {
	m.Logger.Info("email_terkirim",
		slog.String("to", msg.To), slog.String("subject", msg.Subject))
	return nil
}

// NotificationWorker memproses task notification:send.
type NotificationWorker struct {
	users         repository.UserRepository
	tx            *repository.TxManager
	notifications repository.NotificationRepository
	mailer        Mailer
	logger        *slog.Logger
}

func NewNotificationWorker(
	users repository.UserRepository,
	tx *repository.TxManager,
	notifications repository.NotificationRepository,
	mailer Mailer,
	logger *slog.Logger,
) *NotificationWorker {
	return &NotificationWorker{users: users, tx: tx, notifications: notifications,
		mailer: mailer, logger: logger}
}

func (w *NotificationWorker) HandleSend(ctx context.Context, t *asynq.Task) error {
	var job model.NotificationJob
	if err := json.Unmarshal(t.Payload(), &job); err != nil {
		return fmt.Errorf("payload task rusak: %w: %w", err, asynq.SkipRetry)
	}
	var event model.EnrollmentEvent
	if err := json.Unmarshal(job.Payload, &event); err != nil {
		return fmt.Errorf("payload event rusak: %w: %w", err, asynq.SkipRetry)
	}

	user, err := w.users.FindByID(ctx, event.UserID)
	if errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("user %d sudah dihapus: %w", event.UserID, asynq.SkipRetry)
	}
	if err != nil {
		return err
	}

	msg, err := BuildMessage(job.EventType, event, user)
	if err != nil {
		return fmt.Errorf("%w: %w", err, asynq.SkipRetry)
	}

	return w.tx.WithTx(ctx, func(tx repository.DBTX) error {
		claimed, err := w.notifications.WithTx(tx).Claim(ctx, model.Notification{
			OutboxID: job.OutboxID, UserID: user.ID, Channel: "email",
			Subject: msg.Subject, Body: msg.Body,
		})
		if err != nil {
			return err
		}
		if !claimed {
			return nil 
		}
		return w.mailer.Send(ctx, msg)
	})
}

type OutboxRelay struct {
	outbox repository.OutboxRepository
	client *asynq.Client
	logger *slog.Logger
}

func NewOutboxRelay(outbox repository.OutboxRepository, client *asynq.Client, logger *slog.Logger) *OutboxRelay {
	return &OutboxRelay{outbox: outbox, client: client, logger: logger}
}

func (r *OutboxRelay) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.relayOnce(ctx)
		}
	}
}

func (r *OutboxRelay) relayOnce(ctx context.Context) {
	entries, err := r.outbox.FetchPending(ctx, 50)
	if err != nil {
		r.logger.Error("relay_gagal_baca_outbox", slog.String("error", err.Error()))
		return
	}
	for _, e := range entries {
		payload, _ := json.Marshal(model.NotificationJob{
			OutboxID: e.ID, EventType: e.EventType, Payload: e.Payload,
		})
		task := asynq.NewTask(model.TaskSendNotification, payload,
			asynq.MaxRetry(5), asynq.TaskID(fmt.Sprintf("outbox-%d", e.ID)))
		_, err := r.client.EnqueueContext(ctx, task)
		if err != nil && !errors.Is(err, asynq.ErrTaskIDConflict) {
			r.logger.Error("relay_gagal_enqueue",
				slog.Int64("outbox_id", e.ID), slog.String("error", err.Error()))
			return 
		}
		if err := r.outbox.MarkRelayed(ctx, e.ID); err != nil {
			r.logger.Error("relay_gagal_tandai", slog.Int64("outbox_id", e.ID),
				slog.String("error", err.Error()))
			return
		}
	}
}
