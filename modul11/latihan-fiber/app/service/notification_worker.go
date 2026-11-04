package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"

	"latihan-fiber/app/model"
	"latihan-fiber/app/repository"
	"latihan-fiber/helper"
)

// NotificationWorker mengerjakan task "notification:send".
//
// Bagi worker, Asynq adalah framework-nya — sama seperti Fiber bagi API.
// Karena itu method di sini menerima *asynq.Task, seperti method service
// lain menerima *fiber.Ctx.
type NotificationWorker struct {
	users         repository.UserRepository
	notifications repository.NotificationRepository
	tx            *repository.TxManager
	mailer        helper.Mailer
	logger        *slog.Logger
}

func NewNotificationWorker(
	users repository.UserRepository,
	notifications repository.NotificationRepository,
	tx *repository.TxManager,
	mailer helper.Mailer,
	logger *slog.Logger,
) *NotificationWorker {
	return &NotificationWorker{users: users, notifications: notifications,
		tx: tx, mailer: mailer, logger: logger}
}

// Penyebab kegagalan per penerima yang tidak layak di-retry.
var errRecipientGone = errors.New("penerima tidak ditemukan")

// messageBuilder menyusun pesan untuk SATU penerima.
type messageBuilder func(user model.User) (model.Message, error)

// planDeliveries membaca sebuah task dan menentukan siapa saja penerimanya
// serta cara menyusun pesan untuk masing-masing. Fungsi murni (tanpa database,
// Redis, maupun email) sehingga mudah diuji.
//
// Event KRS selalu bertujuan satu mahasiswa; course.quota_changed bertujuan
// seluruh peserta kelas yang dibawa oleh event itu sendiri.
func planDeliveries(job model.NotificationJob) ([]int, messageBuilder, error) {
	switch job.EventType {
	case model.EventEnrollmentCreated, model.EventEnrollmentDropped, model.EventEnrollmentSwapped:
		var event model.EnrollmentEvent
		if err := json.Unmarshal(job.Payload, &event); err != nil {
			return nil, nil, fmt.Errorf("payload event %d rusak: %v", job.OutboxID, err)
		}
		build := func(user model.User) (model.Message, error) {
			return BuildMessage(job.EventType, event, user)
		}
		return []int{event.UserID}, build, nil

	case model.EventCourseQuotaChanged:
		var event model.QuotaChangedEvent
		if err := json.Unmarshal(job.Payload, &event); err != nil {
			return nil, nil, fmt.Errorf("payload event %d rusak: %v", job.OutboxID, err)
		}
		build := func(user model.User) (model.Message, error) {
			return BuildQuotaMessage(event, user), nil
		}
		return event.UserIDs, build, nil

	default:
		return nil, nil, fmt.Errorf("%w: %q", errUnknownEvent, job.EventType)
	}
}

// HandleSend mengembalikan error untuk meminta Asynq melakukan retry nanti,
// atau error yang membungkus asynq.SkipRetry untuk menyatakan "jangan di-retry,
// task ini tidak mungkin berhasil".
//
// Asynq menjamin setiap task dijalankan PALING SEDIKIT satu kali, bukan
// TEPAT satu kali. Task yang sama bisa datang dua kali, misalnya bila
// worker mati setelah mengirim email tetapi sebelum sempat melapor ke Redis.
// Karena itu handler ini harus idempoten: menjalankannya dua kali untuk
// task yang sama harus berakibat sama dengan menjalankannya sekali.
//
// Satu task dapat memiliki banyak penerima (D.2). Setiap penerima diproses
// dalam transaction-nya sendiri: claim (outbox_id, user_id) dan pengiriman
// di-commit bersama. Akibatnya, bila email ke-7 gagal dan task di-retry,
// penerima ke-1 sampai ke-6 sudah punya claim yang ter-commit dan dilewati;
// yang dikerjakan ulang hanya penerima ke-7 dan sesudahnya.
func (w *NotificationWorker) HandleSend(ctx context.Context, t *asynq.Task) error {
	var job model.NotificationJob
	if err := json.Unmarshal(t.Payload(), &job); err != nil {
		return fmt.Errorf("%w: payload task rusak: %v", asynq.SkipRetry, err)
	}

	userIDs, build, err := planDeliveries(job)
	if err != nil {
		   return fmt.Errorf("%w: %v", asynq.SkipRetry, err)
	}

	sent := 0
	permanent := 0
	var firstPermanent error
	for _, userID := range userIDs {
		// Task yang kehabisan waktu (Timeout) atau worker yang sedang
		// dimatikan berhenti di sini; sisa penerima dikerjakan oleh retry.
		if err := ctx.Err(); err != nil {
			return err
		}

		delivered, err := w.deliver(ctx, job, userID, build)
		switch {
		case err == nil:
			if delivered {
				sent++
			}
		case errors.Is(err, asynq.SkipRetry):
			return err // kerusakan pada event itu sendiri: tidak ada gunanya lanjut
		case errors.Is(err, helper.ErrPermanentDelivery), errors.Is(err, errRecipientGone):
			// Satu penerima yang mustahil dijangkau tidak boleh menahan
			// penerima lain. Dicatat, lalu lanjut.
			permanent++
			if firstPermanent == nil {
				firstPermanent = err
			}
		default:
			return err // sementara: minta Asynq melakukan retry
		}
	}
	   if permanent > 0 {
       return fmt.Errorf("%w: %d dari %d penerima gagal permanen, pertama: %v",
           asynq.SkipRetry, permanent, len(userIDs), firstPermanent)
   }

	retry, _ := asynq.GetRetryCount(ctx)
	w.logger.Info("notification_processed",
		slog.Int64("outbox_id", job.OutboxID),
		slog.String("event", job.EventType),
		slog.Int("retry", retry),
		slog.Bool("already_sent", sent == 0),
		slog.Int("recipients", len(userIDs)),
		slog.Int("sent", sent))
	return nil
}

// deliver mengirim pesan kepada SATU penerima, idempoten terhadap pasangan
// (outbox_id, user_id). Mengembalikan true bila email benar-benar dikirim
// pada pemanggilan ini, false bila penerima itu sudah pernah dilayani.
func (w *NotificationWorker) deliver(
	ctx context.Context, job model.NotificationJob, userID int, build messageBuilder,
) (bool, error) {
	user, err := w.users.FindByID(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		// Akunnya sudah dihapus. Melakukan retry tidak akan memunculkannya.
		return false, fmt.Errorf("%w: user %d", errRecipientGone, userID)
	}
	if err != nil {
		return false, err // database sedang bermasalah: layak di-retry
	}

	msg, err := build(user)
	if err != nil {
		return false, fmt.Errorf("%w: %v", asynq.SkipRetry, err)
	}

	alreadySent := false
	err = w.tx.WithTxOnce(ctx, func(tx repository.DBTX) error {
		// Claim dan pengiriman berada di dalam SATU transaction:
		//  - pengiriman gagal  -> claim ikut dibatalkan -> attempt
		//    berikutnya masih dapat mengirim;
		//  - pengiriman sukses -> claim di-commit -> attempt berikutnya
		//    melihat claim ini dan tidak mengirim lagi.
		claimed, err := w.notifications.WithTx(tx).Claim(ctx, model.Notification{
			OutboxID: job.OutboxID, UserID: user.ID, Channel: "email",
			Subject: msg.Subject, Body: msg.Body,
		})
		if err != nil {
			return err
		}
		if !claimed {
			alreadySent = true
			return nil
		}
		return w.mailer.Send(ctx, msg)
	})
	if err != nil {
		return false, err
	}
	return !alreadySent, nil
}
