// Command redeliver mengirim salinan ganda sebuah task notifikasi langsung
// ke Redis, melewati relay. Dipakai pada uji C.5 (idempotency) dan D.2.
//
// CATATAN: berkas ini adalah rekonstruksi mahasiswa dari deskripsi di modul
// ("alat uji dari dosen"). Bila berkas asli dari dosen tersedia, pakai yang
// asli. Perilaku yang dibutuhkan uji C.5: setiap salinan harus punya TaskID
// BERBEDA dari "outbox-<id>", sebab TaskID itu dipakai relay dan akan
// ditolak sebagai konflik bila sudah ada.
//
// Pemakaian (dari folder proyek, agar .env terbaca):
//
//	go run ./tools/redeliver -outbox 42 -copies 5
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/hibiken/asynq"

	"latihan-fiber/app/model"
	"latihan-fiber/config"
	"latihan-fiber/database"
)

func main() {
	outboxID := flag.Int64("outbox", 0, "id baris outbox yang akan dikirim ulang")
	copies := flag.Int("copies", 5, "jumlah salinan task yang dimasukkan ke Redis")
	flag.Parse()

	if *outboxID < 1 || *copies < 1 {
		fmt.Fprintln(os.Stderr, "pemakaian: go run ./tools/redeliver -outbox <id> -copies <n>")
		os.Exit(2)
	}

	config.LoadEnv()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gagal terhubung ke database:", err)
		os.Exit(1)
	}
	defer pool.Close()

	job := model.NotificationJob{OutboxID: *outboxID}
	var payload []byte
	err = pool.QueryRow(ctx,
		`SELECT event_type, payload FROM outbox WHERE id = $1`, *outboxID,
	).Scan(&job.EventType, &payload)
	if err != nil {
		fmt.Fprintf(os.Stderr, "baris outbox %d tidak dapat dibaca: %v\n", *outboxID, err)
		os.Exit(1)
	}
	job.Payload = payload

	body, err := json.Marshal(job)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gagal menyusun task:", err)
		os.Exit(1)
	}

	client := asynq.NewClient(config.RedisOpt())
	defer client.Close()

	for i := 1; i <= *copies; i++ {
		// Tanpa asynq.TaskID: Asynq membuat ID acak untuk setiap salinan.
		info, err := client.EnqueueContext(ctx,
			asynq.NewTask(model.TaskSendNotification, body),
			asynq.Queue(model.QueueNotifications),
			asynq.MaxRetry(5),
			asynq.Timeout(30*time.Second),
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "salinan %d gagal di-enqueue: %v\n", i, err)
			os.Exit(1)
		}
		fmt.Printf("salinan %d/%d di-enqueue: id=%s queue=%s\n", i, *copies, info.ID, info.Queue)
	}
}
