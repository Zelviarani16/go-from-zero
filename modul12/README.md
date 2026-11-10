# Modul 12 — Testing, API Documentation (Swagger), dan Docker Deployment

> **Praktikum Pemrograman Backend Lanjut** | D4 Teknik Informatika – Fakultas Vokasi, Universitas Airlangga  
> Pertemuan 12 | Unit/Integration Test, Test Double, Coverage, Mutation Testing, OpenAPI (swag), Multi-stage Docker, Docker Compose

Modul ini hanya memakai satu subproyek: `latihan-fiber`. Pengujian kini dilakukan dengan `go test` (dapat diulang oleh siapa pun), kontrak API didokumentasikan dengan Swagger, dan seluruh sistem (API, worker, PostgreSQL, MongoDB, Redis) dijalankan dengan satu perintah `docker compose up -d --build`.

Modul 12 melanjutkan **Modul 11** (outbox, worker, Redis, notifikasi), sedangkan kode Modul 11 tidak pernah dikirim. Agar seluruh tes Modul 12 dapat dikompilasi, saya **menyusun ulang lapisan Modul 11 secara minimal** dari cara tes dan anotasi memakainya. **Bila Anda sudah punya kode Modul 11 sendiri**, pakailah itu: ambil hanya berkas tes (`*_test.go`, `tests/`), anotasi Swagger, `Dockerfile`, `.dockerignore`, `docker-compose.yml`, dan perubahan `route.go`/`main.go`, lalu sesuaikan nama method seperlunya.

| Berkas hasil penyusunan ulang (Modul 11) | Isi |
|---|---|
| `migrations/008_outbox_notifications.sql` | tabel `outbox`, `notifications` (UNIQUE `outbox_id`), permission `queue:monitor` |
| `app/model/notification.go` | `EnrollmentEvent`, `Notification`, `NotificationJob`, `QueueStats`, konstanta event |
| `app/repository/outbox_repository.go`, `notification_repository.go` | `Insert`, `FetchPending`, `Claim` (`ON CONFLICT (outbox_id) DO NOTHING`) |
| `app/service/notification_rules.go` | `BuildMessage` (aturan murni) |
| `app/service/notification_worker.go` | `HandleSend` (asynq, `SkipRetry`) dan `OutboxRelay` |
| `app/service/notification_service.go` | `GET /notifications/mine`, `GET /admin/queue` |
| `app/service/course_service.go` | `NewCourseService(courses, outbox, tx)`; Enroll/Drop/Swap menulis event ke outbox dalam transaction yang sama |
| `main.go` | flag `-role=api` / `-role=worker` |

## Struktur

```text
Modul12/
├── README.md
├── Postman_Modul12.postman_collection.json   # C.2 (Swagger) dan C.3 (Docker)
├── Laporan_Modul12_Kerangka.docx             # kerangka Tugas12_NIM.pdf
├── puzzle-asli/B1-1 ... B1-9/                # satu berkas per kesalahan, untuk bukti "sebelum"
└── latihan-fiber/
    ├── app/service/        # *_test.go: unit, fake, component, white-box, worker
    ├── tests/integration/  # main_test.go, repository, endpoint KRS, swap, drop
    ├── docs/               # docs.go SEMENTARA; ditimpa oleh "go tool swag init"
    ├── Dockerfile  .dockerignore  docker-compose.yml
    ├── .env.test.example   # salin menjadi .env.test
    └── migrations/         # 001-008
```

## Persiapan (sekali)

```powershell
cd latihan-fiber
go get github.com/hibiken/asynq
go get -tool github.com/swaggo/swag/cmd/swag@v1.16.6
go get github.com/gofiber/swagger@v1.1.1
go mod tidy
go tool swag --version                # mencetak v1.16.4 itu normal (lihat Langkah 9)

psql -U postgres -c "CREATE DATABASE praktikum_backend_test;"
copy .env.test.example .env.test      # lalu sesuaikan password
psql -U postgres -d praktikum_backend -f migrations/008_outbox_notifications.sql
```

Tambahkan ke `.env`: `REDIS_ADDR=localhost:6379` dan `SWAGGER_ENABLED=true`. Untuk Docker, `.env` wajib berisi `DB_PASSWORD` dan `JWT_SECRET`.

## Menjalankan

| Tujuan | Perintah |
|---|---|
| Seluruh unit test (T1) | `go test -count=1 ./...` |
| Acak urutan, ulang 5 kali (T2) | `go test -shuffle=on -count=5 ./app/service/` |
| Coverage (T3) | `go test -coverprofile=coverage.out ./app/service/` lalu `go tool cover -func=coverage.out` |
| Integration test (T4) | `go test -tags=integration -count=1 -v ./tests/integration/` |
| Race detector | `go test -race -count=1 ./app/service/` (Windows butuh gcc) |
| Dokumentasi | `go tool swag init` lalu `go run . -role=api`, buka `http://localhost:3000/swagger/index.html` |
| Seluruh sistem | `docker compose up -d --build`, API di `http://localhost:8080` |

Setelah mengubah anotasi, **jalankan `go tool swag init` lagi** dan commit folder `docs/`.

## Reproduksi kesalahan B1 (puzzle)

Berkas di `latihan-fiber/` adalah versi **sudah diperbaiki**. Untuk memperlihatkan gejala sebuah kesalahan: salin satu berkas dari `puzzle-asli/B1-N/` menimpa berkas pada path yang sama di `latihan-fiber/`, jalankan perintah pemeriksa, ambil tangkapan layar, lalu kembalikan berkas yang diperbaiki (`git checkout -- <berkas>` atau salin ulang). Kerjakan satu per satu.

| Kode | Berkas | Pemeriksa |
|---|---|---|
| B1-1 | `app/service/review_service_test.go` | `go test -shuffle=on -count=5 ./app/service/` (T2) |
| B1-2 | `app/service/review_errors_test.go` | `go vet ./app/service/` / `go test ./app/service/` (compiler) |
| B1-3 | `app/service/notification_worker_test.go` | `go test -count=1 -run HandleSend -v ./app/service/` (T1) |
| B1-4 | `tests/integration/main_test.go` | `go test -tags=integration -count=1 -v ./tests/integration/` (T4) |
| B1-5 | `tests/integration/main_test.go` | mutation T6 (test tetap hijau) |
| B1-6 | `tests/integration/main_test.go` | T4 (panic nil pointer) |
| B1-7 | `tests/integration/main_test.go` | T4 (kelas tidak ditemukan) |
| B1-8 | `app/service/course_rules_test.go` | mutation T5 (test tetap hijau) |
| B1-9 | `app/service/fakes_test.go` | compiler (T1) |

## Postman

Impor `Postman_Modul12.postman_collection.json`. Tambahkan **tiga variabel** ke environment `go-from-zero-local`: `root_fiber` = `http://localhost:3000`, `root_docker` = `http://localhost:8080`, `base_docker` = `http://localhost:8080/api/v1`. `go test` tidak dapat dilakukan lewat Postman; collection hanya untuk C.2 dan C.3.

## Yang belum pernah dijalankan di lingkungan penyusun

Tidak ada Docker daemon, jaringan, maupun dependensi Go (asynq, swag, pgx, fiber) di lingkungan penyusun. Yang **sudah dijalankan sungguhan**: unit test aturan murni (22 subtest, coverage 100% untuk `WithinCreditLimit`, `CreditsAfterSwap`, `NormalizeTags`, `BuildMessage`), mutation T5 sebelum dan sesudah perbaikan, `-shuffle -count=5` pada aturan murni, dan `docker compose config` (termasuk penolakan saat secret kosong). **Belum dijalankan**: kompilasi penuh, integration test, `swag init`, `docker build`, `docker compose up`. Jalankan dan buktikan dengan tangkapan layar.
