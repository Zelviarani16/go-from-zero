package service

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"

	"latihan-fiber/app/model"
	"latihan-fiber/app/repository"
	"latihan-fiber/helper"
)

type QueueInspector interface {
	Info(ctx context.Context) (pending, active, retry, archived int, err error)
}

type asynqInspector struct{ inspector *asynq.Inspector }

func NewAsynqInspector(redisAddr string) QueueInspector {
	return &asynqInspector{inspector: asynq.NewInspector(asynq.RedisClientOpt{Addr: redisAddr})}
}

func (a *asynqInspector) Info(_ context.Context) (int, int, int, int, error) {
	info, err := a.inspector.GetQueueInfo("default")
	if errors.Is(err, asynq.ErrQueueNotFound) {
		return 0, 0, 0, 0, nil 
	}
	if err != nil {
		return 0, 0, 0, 0, err
	}
	return info.Pending, info.Active, info.Retry, info.Archived, nil
}

type NotificationService struct {
	notifications repository.NotificationRepository
	outbox        repository.OutboxRepository
	inspector     QueueInspector
}

func NewNotificationService(
	notifications repository.NotificationRepository,
	outbox repository.OutboxRepository,
	inspector QueueInspector,
) *NotificationService {
	return &NotificationService{notifications: notifications, outbox: outbox, inspector: inspector}
}

func (s *NotificationService) Mine(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	current, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("belum terautentikasi")
	}
	list, err := s.notifications.FindByUser(ctx, current.UserID)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "notifikasi berhasil diambil", list)
}

func (s *NotificationService) Monitor(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	pending, relayed, err := s.outbox.Counts(ctx)
	if err != nil {
		return helper.Internal(err)
	}
	stats := model.QueueStats{OutboxPending: pending, OutboxRelayed: relayed}
	qp, qa, qr, qx, qerr := s.inspector.Info(ctx)
	if qerr != nil {
		stats.QueueError = qerr.Error()
	} else {
		stats.QueuePending, stats.QueueActive, stats.QueueRetry, stats.QueueArchived = qp, qa, qr, qx
	}
	return helper.Success(c, fiber.StatusOK, "keadaan queue berhasil diambil", stats)
}
