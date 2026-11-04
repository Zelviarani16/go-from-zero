package helper

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"latihan-fiber/app/model"
)

// Uji E1: yang dipakai worker adalah *LogMailer; nilai LogMailer tidak
// memenuhi interface Mailer karena Send berpenerima pointer.
var _ Mailer = (*LogMailer)(nil)

func TestLogMailerFailsEveryNthAttempt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mail.log")
	mailer, err := NewLogMailer(path, 0, 3)
	if err != nil {
		t.Fatalf("NewLogMailer: %v", err)
	}

	msg := model.Message{To: "mhsuji@student.unair.ac.id", Subject: "uji"}
	for attempt := 1; attempt <= 6; attempt++ {
		err := mailer.Send(context.Background(), msg)
		wantFail := attempt%3 == 0
		if wantFail != (err != nil) {
			t.Fatalf("attempt %d: err = %v, harapan gagal = %v", attempt, err, wantFail)
		}
		if wantFail && !errors.Is(err, ErrTemporaryDelivery) {
			t.Errorf("attempt %d: harapan ErrTemporaryDelivery, dapat %v", attempt, err)
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("membaca log: %v", err)
	}
	if lines := strings.Count(string(data), "\n"); lines != 4 {
		t.Errorf("baris log = %d, harapan 4 (6 attempt dikurangi 2 yang gagal)", lines)
	}
}

func TestLogMailerInvalidDomainIsPermanent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mail.log")
	mailer, err := NewLogMailer(path, 0, 0)
	if err != nil {
		t.Fatalf("NewLogMailer: %v", err)
	}

	err = mailer.Send(context.Background(), model.Message{To: "salah@kampus.invalid"})
	if !errors.Is(err, ErrPermanentDelivery) {
		t.Fatalf("harapan ErrPermanentDelivery, dapat %v", err)
	}
	if errors.Is(err, ErrTemporaryDelivery) {
		t.Error("kegagalan permanen tidak boleh terbaca sebagai sementara")
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Error("email yang gagal tidak boleh ditulis ke log")
	}
}

func TestLogMailerStopsWhenContextCancelled(t *testing.T) {
	mailer, err := NewLogMailer(filepath.Join(t.TempDir(), "mail.log"), time.Hour, 0)
	if err != nil {
		t.Fatalf("NewLogMailer: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err = mailer.Send(ctx, model.Message{To: "a@b.id"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("harapan context.Canceled, dapat %v", err)
	}
}
