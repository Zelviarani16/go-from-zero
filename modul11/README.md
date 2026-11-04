# Modul 11 — Background Jobs & Asynchronous Processing

> Pertemuan 11 | Job Queue dengan Asynq (Redis), Transactional Outbox Pattern, At-Least-Once Delivery, Worker Idempoten, Dead-Letter Queue, dan Dual-Role Architecture

---

Modul 11 memperluas arsitektur REST API yang telah dibangun pada modul-modul sebelumnya (Clean Architecture, Fiber, PostgreSQL ACID Transactions, JWT, RBAC, dan Poliglot Persistence MongoDB). Fokus utama modul ini adalah menerapkan pemrosesan latar belakang (*asynchronous background processing*) menggunakan **Job Queue** dan menyelesaikan permasalahan inkonsistensi data lintas sistem (*dual-write problem*) melalui pola **Transactional Outbox Pattern**.

Prinsip fundamental pada pertemuan ini: **pekerjaan lambat dan bergantung pada pihak ketiga tidak boleh menahan siklus hidup HTTP request/response**. Sejak Modul 9, transaksi pendaftaran Kartu Rencana Studi (KRS) berjalan sangat cepat di PostgreSQL dalam hitungan milidetik. Namun, pengiriman notifikasi email konfirmasi membutuhkan waktu 1–2 detik, memiliki latensi jaringan tak menentu, dan sewaktu-waktu dapat mengalami *downtime*. Modul ini memisahkan pencatatan data bisnis dari pengiriman email tanpa mengorbankan keandalan:
- **`latihan-fiber`**: Integrasi modul utama KRS dengan pencatatan event ke tabel *outbox* di dalam transaksi PostgreSQL yang sama, *relay background process* ke antrean Redis via Asynq, worker idempoten dengan penjaminan *at-least-once delivery*, penanganan kegagalan (*dead-letter queue / exponential backoff*), serta siaran (*broadcast*) perubahan kuota kelas ke seluruh peserta terdaftar (Tugas Mandiri D.2).

---

## Tujuan Pembelajaran

Setelah menyelesaikan modul ini, mahasiswa diharapkan mampu:

1. **Memahami Konsep Asynchronous Processing & Background Jobs:** Memindahkan proses lambat (seperti pengiriman email tiruan 1,5 detik) keluar dari jalur kritis HTTP request handler agar latensi API tetap rendah (beberapa milidetik) dan responsif.
2. **Memahami Problem Dual-Write & Transactional Outbox Pattern:** Menjelaskan bahaya memanggil antrean eksternal (Redis/SMTP) langsung di dalam atau setelah transaksi database, serta mengimplementasikan tabel `outbox` yang diisi dalam transaksi PostgreSQL yang sama dengan mutasi data bisnis.
3. **Menerapkan Polling Publisher (Outbox Relay):** Membangun komponen *relay* periodik yang membaca event belum terbit (`published_at IS NULL`) dari PostgreSQL menggunakan teknik *locking* aman (`FOR UPDATE SKIP LOCKED`) dan menerbitkannya ke broker antrean Redis.
4. **Integrasi Job Queue Asynq & Redis:** Mengonfigurasi client dan worker server menggunakan pustaka Asynq berbasis Redis, menetapkan nama antrean (`notifications`), batasan *concurrency*, *timeout*, dan jumlah maksimal *retry*.
5. **Menerapkan At-Least-Once Delivery & Worker Idempoten:** Mengelola kemungkinan pengiriman ulang task duplikat akibat crash atau network split dengan menerapkan mekanisme *idempotency claim* di database PostgreSQL (`UNIQUE (outbox_id, user_id)`).
6. **Menerapkan Retry Policy & Dead-Letter Queue (DLQ):** Membedakan kesalahan sementara (*transient error* yang layak di-retry otomatis dengan *exponential backoff*) dengan kesalahan permanen (*fatal error* seperti alamat domain `.invalid` yang harus langsung dihentikan menggunakan `asynq.SkipRetry` menuju status *archived*).
7. **Arsitektur Dual-Role Monolith (`-role` flag):** Menjalankan aplikasi Go yang sama baik sebagai HTTP API web server (`-role=api` port 3000) maupun sebagai Background Worker (`-role=worker`) dari satu biner terpadu.
8. **Multi-Recipient Fan-Out & Transactional Safety (Tugas D.2):** Menangani event broadcast perubahan kuota kelas (`course.quota_changed`) ke seluruh mahasiswa peserta terdaftar dengan pemrosesan satu transaksi per penerima agar aman dari *timeout* dan *partial failures*.

---

## Struktur Proyek

```text
modul11/
├── README.md                           # Dokumentasi panduan Modul 11 (berkas ini)
└── latihan-fiber/                      # Proyek Layanan KRS & Background Processing
    ├── app/
    │   ├── model/                      # Model entitas (notification.go, course.go, user.go, auth.go, review.go)
    │   ├── repository/                 # OutboxRepository, NotificationRepository, CourseRepository, & DBTX
    │   └── service/                    # OutboxRelay, NotificationWorker, CourseService, & Unit Tests
    ├── config/                         # Environment loader, queue.go (Asynq config), & logger zerolog
    ├── database/                       # Koneksi postgres.go & mongo.go
    ├── helper/                         # Mailer interface, LogMailer mock, errors, validator, & security
    ├── middleware/                     # Middleware JWT authentication & RBAC authorization
    ├── migrations/                     # DDL skema PostgreSQL 001-009 (008 outbox, 009 multi-recipient)
    ├── route/                          # Registrasi rute REST API (/courses, /notifications, /admin/queue)
    ├── scripts/                        # Skrip SQL pembantu (reset.sql)
    ├── tools/
    │   ├── loadtest/                   # Tool pengujian konkurensi KRS
    │   └── redeliver/                  # Tool simulasi pengiriman ulang task duplikat (C.5)
    ├── reset11.sql                     # Skrip pembersihan data tabel outbox & notifications
    ├── worker.go                       # Entrypoint background worker daemon
    └── main.go                         # Inisialisasi aplikasi dengan flag -role (api / worker)
```

---

## Arsitektur Komponen

| Komponen | Teknologi / Berkas | Peran dan Tanggung Jawab Arsitektural |
|---|---|---|
| **API Server (Producer)** | Fiber (`main.go -role=api`) | Menangani HTTP request mahasiswa/admin, mengeksekusi logika bisnis KRS, dan menulis event ke tabel `outbox` di dalam transaksi database yang sama. |
| **Relational Store** | PostgreSQL (`praktikum_backend`) | Menyimpan data operasional (`courses`, `enrollments`), tabel `outbox` (antrean persistent di SQL), dan tabel `notifications` (riwayat & token klaim idempoten). |
| **Outbox Relay** | `app/service/outbox_relay.go` | Background goroutine yang melakukan polling tabel `outbox` secara berkala (default tiap 1.000 ms), meng-enqueue task ke Redis, dan menandai `published_at`. |
| **Message Broker / Queue** | Memurai / Redis (Port 6379) | Menyimpan antrean task Asynq (`asynq:{notifications}:*`), mengelola penjadwalan retry, dan status antrean (*pending*, *active*, *retry*, *archived*). |
| **Background Worker (Consumer)**| Asynq Server (`worker.go`) | Mengambil task dari antrean Redis dengan konkurensi terkontrol (5 worker goroutine), melakukan *claim* idempoten di PostgreSQL, dan memicu pengiriman email. |
| **Mock Mailer Service** | `helper/mailer.go` (`LogMailer`) | Menyimulasikan pengiriman email dengan latensi 1,5 detik per pesan, mencatat keluaran ke `logs/mail.log`, serta mendukung simulasi kegagalan terkontrol. |

---

## Pemetaan Tujuan Pembelajaran ke Implementasi

| # | Konsep / Materi | Lokasi Berkas & Fungsi Kunci | Implementasi Konkret di `latihan-fiber` |
|---|---|---|---|
| 1 | Asynchronous Decoupling | `app/service/course_service.go` | Pendaftaran KRS tidak memanggil pengiriman email secara langsung; handler HTTP selesai dalam < 10 ms. |
| 2 | Transactional Outbox Pattern | `app/service/course_service.go` (`Enroll`, `Drop`, `Swap`) | Menulis data KRS dan `s.outbox.WithTx(tx).Insert(...)` dalam blok `tx.Commit()` atomik PostgreSQL. |
| 3 | Polling Publisher / Relay | `app/service/outbox_relay.go` (`RelayOnce`, `publishBatch`) | Polling dengan `FetchUnpublished` ber-locking aman, *publish* ke Asynq, lalu tandai `MarkPublished`. |
| 4 | Asynq Job Queue Config | `config/queue.go` (`NewQueueClient`, `NewWorkerServer`) | Konfigurasi Redis connection pool, antrean `notifications: 1`, timeout 30s, dan maksimal retry 5 kali. |
| 5 | Idempotent Delivery Claim | `app/repository/notification_repository.go` (`Claim`) | Memanfaatkan constraint unik `(outbox_id, user_id)` di tabel `notifications` sebagai filter pencegah duplikasi. |
| 6 | Retry vs Dead-Letter Queue | `app/service/notification_worker.go` (`HandleSend`) | Error jaringan memicu retry otomatis (eksponensial backoff); format `.invalid` dibungkus `asynq.SkipRetry`. |
| 7 | Dual-Role Entrypoint | `main.go` (`flag.String("role", "api", ...)`) | Memisahkan inisialisasi Fiber API server (`-role=api`) dan Asynq consumer daemon (`-role=worker`). |
| 8 | Multi-Recipient Broadcast | `app/service/course_service.go` (`UpdateQuota`) & worker | `course.quota_changed` menyimpan daftar peserta; worker memproses per mahasiswa dalam transaksi terisolasi. |

---

## Landasan Arsitektur & Konsep Kunci

### 1. Dual-Write Problem vs. Transactional Outbox Pattern
Ketika sebuah sistem harus memperbarui database sekaligus mengirim pesan ke antrean eksternal (dual-write), selalu ada celah kegagalan yang tidak dapat dilindungi oleh transaksi biasa:
- **Kirim Antrean Lalu Commit DB:** Jika commit database gagal (misal kuota penuh atau constraint violation), email sudah terlanjur dikirim ke mahasiswa padahal status pendaftarannya gagal.
- **Commit DB Lalu Kirim Antrean:** Jika server crash atau Redis mati tepat setelah commit database, event hilang selamanya dan mahasiswa tidak pernah menerima konfirmasi.

**Solusi Transactional Outbox:**
Event notifikasi disimpan sebagai baris data di tabel `outbox` pada PostgreSQL menggunakan transaksi ACID yang sama dengan mutasi tabel `courses` dan `enrollments`. Jika transaksi dibatalkan (*rollback*), baris outbox ikut terhapus. Komponen independen (*Outbox Relay*) bertugas menjamin event yang telah tersimpan di outbox sampai ke Redis (*guaranteed delivery*).

### 2. Polling Publisher & Pencegahan Race Condition
Outbox Relay secara berkala mengeksekusi kueri penarikan event:
```sql
SELECT id, event_type, payload
FROM outbox
WHERE published_at IS NULL
ORDER BY id ASC
LIMIT $1
FOR UPDATE SKIP LOCKED;
```
Klausul `FOR UPDATE SKIP LOCKED` memastikan jika di masa mendatang terdapat beberapa instance relay yang berjalan bersamaan, instance-instance tersebut tidak akan saling memblokir dan tidak akan mengambil baris event yang sama (*no lock contention, no duplicate fetch*).

### 3. Jaminan At-Least-Once Delivery & Worker Idempoten
Pesan di dalam sistem terdistribusi menganut prinsip **At-Least-Once Delivery** (pesan dijamin sampai setidaknya satu kali, namun berpotensi terkirim lebih dari satu kali jika terjadi crash sesaat setelah relay atau worker bekerja).

Untuk mencegah email ganda diterima mahasiswa saat terjadi *redelivery*, worker menerapkan pola **Idempotency Claim**:
1. Sebelum mengirim email, worker membuka transaksi di PostgreSQL dan memanggil:
   ```sql
   INSERT INTO notifications (outbox_id, user_id, recipient, subject, body, sent_at)
   VALUES ($1, $2, $3, $4, $5, NOW())
   ON CONFLICT (outbox_id, user_id) DO NOTHING
   RETURNING id;
   ```
2. Jika `RETURNING id` bernilai kosong (artinya baris claim sudah ada), worker langsung mengabaikan pengiriman (*early exit*) tanpa melakukan pengiriman email ulang.
3. Operasi klaim dan pengiriman email diikat dalam satu transaksi terkontrol sehingga jika terjadi error pengiriman, klaim ikut di-rollback dan task dapat dicoba ulang pada jadwal retry berikutnya.

### 4. Klasifikasi Kesalahan: Transient vs. Permanent Error
Tidak semua kegagalan pengiriman harus dicoba ulang:
- **Transient Error (Sementara):** Gangguan koneksi database sesaat, timeout soket jaringan, atau SMTP server sibuk. Worker mengembalikan `error` biasa, sehingga Asynq menjadwalkan percobaan ulang (attempt 1/6 hingga 6/6) dengan jeda waktu eksponensial (*exponential backoff*).
- **Permanent Error (Permanen):** Alamat tujuan terbukti salah format (misal berakhiran domain `.invalid` atau email tidak terdaftar). Mencoba ulang jutaan kali tidak akan membuatnya berhasil. Worker membungkus kesalahan menggunakan `asynq.SkipRetry`:
  ```go
  return fmt.Errorf("%w: %v", asynq.SkipRetry, err)
  ```
  Asynq akan langsung menghentikan siklus retry dan memindahkan task ke status *archived* (Dead-Letter Queue).

### 5. Multi-Recipient Broadcast (Tugas Mandiri D.2)
Pada fitur pembaruan kuota kelas oleh Admin (`PATCH /api/v1/courses/:id`), satu perubahan data berdampak pada banyak mahasiswa peserta kelas:
- Daftar seluruh ID peserta difoto (*snapshot*) di dalam transaksi yang sama tepat sesudah `UPDATE courses` memegang kunci baris.
- Event `course.quota_changed` dicatat dengan memuat seluruh daftar penerima di payload-nya.
- Pada sisi worker, pemrosesan dilakukan secara berulang (*loop*) dengan **satu transaksi database independen per penerima**. Jika pengiriman ke penerima ke-7 gagal, task di-retry, dan penerima 1–6 yang telah memiliki status claim ter-commit tidak akan dikirimi email ulang.

---

## Alur Integrasi Asynchronous & Outbox (Mermaid)

```mermaid
sequenceDiagram
    autonumber
    actor Mhs as Mahasiswa (Klien)
    participant API as Fiber API (Producer)
    participant PG as PostgreSQL (ACID)
    participant Relay as Outbox Relay
    participant Redis as Redis (Asynq Broker)
    participant Worker as Asynq Worker (Consumer)
    participant Mail as Mock Mailer (Log)

    rect rgb(235, 245, 255)
        Note over Mhs, PG: 1. Transaksi KRS & Pencatatan Outbox
        Mhs->>API: POST /api/v1/courses/:id/enroll
        API->>PG: BEGIN TRANSACTION
        API->>PG: INSERT enrollments & UPDATE courses (quota)
        API->>PG: INSERT INTO outbox (event_type, payload)
        API->>PG: COMMIT
        API-->>Mhs: 201 Created (KRS Sukses, < 15ms)
    end

    rect rgb(255, 250, 235)
        Note over Relay, Redis: 2. Penerbitan Asynchronous (Outbox Relay)
        loop Setiap 1.000 ms
            Relay->>PG: SELECT FOR UPDATE SKIP LOCKED WHERE published_at IS NULL
            PG-->>Relay: Daftar Event Outbox
            Relay->>Redis: asynq.Enqueue (Task "notification:send", queue "notifications")
            Redis-->>Relay: Enqueued OK
            Relay->>PG: UPDATE outbox SET published_at = NOW() WHERE id IN (...)
        end
    end

    rect rgb(235, 255, 245)
        Note over Redis, Mail: 3. Konsumsi & Eksekusi Idempoten (Worker)
        Redis->>Worker: Dispatch Task (Payload Outbox)
        Worker->>PG: BEGIN TRANSACTION
        Worker->>PG: INSERT INTO notifications ON CONFLICT (outbox_id, user_id) DO NOTHING
        alt Sudah Pernah Diklaim (Duplikat / Redelivery)
            PG-->>Worker: 0 rows affected
            Worker->>PG: ROLLBACK
            Worker-->>Redis: Acknowledge Task (Success, No-op)
        else Belum Pernah Diklaim
            PG-->>Worker: Claim ID Created
            Worker->>Mail: Send(recipient, subject, body) (1,5 detik)
            alt Pengiriman Berhasil
                Mail-->>Worker: Success (Log to mail.log)
                Worker->>PG: COMMIT
                Worker-->>Redis: Acknowledge Task Complete
            else Gagal Permanen (Alamat .invalid)
                Mail-->>Worker: ErrPermanentDelivery
                Worker->>PG: ROLLBACK
                Worker-->>Redis: asynq.SkipRetry -> Pindah ke Archived (DLQ)
            else Gagal Sementara (Network Timeout)
                Mail-->>Worker: ErrTransient
                Worker->>PG: ROLLBACK
                Worker-->>Redis: Error -> Jadwalkan Retry Eksponensial (1/6 .. 6/6)
            end
        end
    end
```

---

## Sembilan Kesalahan yang Ditanam (E1–E9) dan Solusinya

Pada Modul 11, terdapat 9 kesalahan yang sengaja ditanam (3 kesalahan kompilator dan 6 kesalahan logika/perilaku) yang berhasil diidentifikasi, dibuktikan, dan diperbaiki:

| # | Jenis | Berkas & Lokasi | Gejala / Pesan Kesalahan | Akar Masalah | Solusi / Perbaikan |
|---|---|---|---|---|---|
| **E1** | Compiler | `helper/mailer.go`<br>`NewLogMailer` | `LogMailer does not implement Mailer (method Send has pointer receiver)` | `Send` memiliki receiver pointer `*LogMailer`, tetapi konstruktor mengembalikan value `LogMailer{...}`. | Mengembalikan pointer: `return &LogMailer{...}`. |
| **E2** | Compiler | `app/service/outbox_relay.go`<br>`publish` | `cannot use job (type model.NotificationJob) as []byte in argument to asynq.NewTask` | `asynq.NewTask` menuntut payload bertipe slice byte mentah (`[]byte`), bukan struct. | Melakukan serialisasi payload via `json.Marshal(job)` sebelum memanggil `asynq.NewTask`. |
| **E3** | Compiler | `app/service/notification_worker.go`<br>`HandleSend` | `cannot use worker.HandleSend ... as func(context.Context, *asynq.Task) error` di `worker.go` | Tanda tangan parameter handler menggunakan `asynq.Task` (value), bukan pointer. | Mengubah parameter fungsi menjadi pointer `t *asynq.Task`. |
| **E4** | Perilaku | `config/queue.go`<br>`NewWorkerServer` | API 201 sukses, baris outbox terkirim, tetapi notifikasi tidak pernah sampai ke worker (`queue.pending` naik terus). | Konfigurasi worker mendengarkan queue bernama `model.TaskSendNotification` (nama task), padahal relay memasukkan task ke queue `model.QueueNotifications` (`notifications`). | Menyelaraskan nama antrean worker: `Queues: map[string]int{model.QueueNotifications: 1}`. |
| **E5** | Perilaku | `app/service/outbox_relay.go`<br>`RelayOnce` | Saat Redis mati, event ditandai sudah terbit (`published_at` terisi) meskipun gagal di-enqueue ke Redis. | Slice ID `ids = append(ids, e.ID)` dieksekusi sebelum pemanggilan `r.publish` berhasil. | Memindahkan `append(ids, e.ID)` setelah operasi `publish` dipastikan sukses tanpa error. |
| **E6** | Perilaku | `app/service/course_service.go`<br>`Enroll` | Pendaftaran duplikat (409 Conflict) tetap meninggalkan baris event di tabel outbox. | Pemanggilan `s.outbox.Insert` menggunakan koneksi pool independen tanpa membungkusnya di dalam transaksi KRS. | Menggunakan transaksi bersama: `s.outbox.WithTx(tx).Insert(...)`. |
| **E7** | Perilaku | `app/service/course_service.go`<br>`Drop` | Mahasiswa yang keluar kelas menerima email bersubjek "berhasil terdaftar" alih-alih "keluar dari kelas". | Salah penggunaan konstanta event: menggunakan `EventEnrollmentCreated`. | Mengganti konstanta event menjadi `model.EventEnrollmentDropped`. |
| **E8** | Perilaku | `app/service/notification_worker.go`<br>`HandleSend` | Saat mailer gagal (`MAILER_FAIL_EVERY=3`), email tidak pernah dikirim ulang karena status sudah terlanjur ter-claim. | Klaim notifikasi (`w.notifications.Claim`) berjalan di luar transaksi worker (auto-commit sendiri). | Membungkus operasi klaim ke dalam transaksi worker: `w.notifications.WithTx(tx).Claim(...)`. |
| **E9** | Perilaku | `app/service/notification_worker.go`<br>`HandleSend` | Alamat email `.invalid` dicoba berulang-ulang sampai attempt 6/6 alih-alih langsung diarsipkan. | Pembungkusan error format `fmt.Errorf("%v: %w", ...)` membuat Asynq gagal mendeteksi sentinel `asynq.SkipRetry`. | Memperbaiki format error wrap: `fmt.Errorf("%w: %v", asynq.SkipRetry, err)`. |

---

## Daftar Endpoint REST API

Seluruh endpoint utama menggunakan awalan `/api/v1`.

| Method | Endpoint | Hak Akses | Deskripsi & Operasi Latar Belakang |
|---|---|---|---|
| `GET` | `/health` | Publik | Health check ketersediaan server, pool PostgreSQL, client MongoDB, dan ping Redis Memurai. |
| `POST` | `/auth/login` | Publik | Autentikasi pengguna & penerbitan token JWT. |
| `POST` | `/courses/:id/enroll` | Login (Mahasiswa) | Mendaftar kelas KRS (ACID transaction + pencatatan event `enrollment.created` di outbox). |
| `DELETE`| `/courses/:id/enroll` | Login (Mahasiswa) | Keluar dari kelas KRS (ACID transaction + pencatatan event `enrollment.dropped` di outbox). |
| `POST` | `/courses/swap` | Login (Mahasiswa) | Menukar jadwal kelas secara atomik (ACID transaction + pencatatan event `enrollment.swapped`). |
| `PATCH`| `/courses/:id` | Admin (`course:update`) | Memperbarui kuota kelas & memicu event broadcast `course.quota_changed` ke semua peserta (Tugas D.2). |
| `GET` | `/students/:id/notifications` | Pemilik / Admin | Mengambil riwayat pengiriman email konfirmasi mahasiswa dari tabel `notifications`. |
| `GET` | `/admin/queue` | Admin (`queue:monitor`)| Monitoring metrik antrean Asynq (jumlah task *pending*, *active*, *retry*, dan *archived*). |

---

## Panduan Menjalankan & Verifikasi

### 1. Persiapan Lingkungan & Database
1. Pastikan layanan Redis / Memurai telah aktif di port default `6379`:
   ```powershell
   redis-cli ping
   # Output: PONG
   ```
2. Jalankan migrasi tabel `outbox`, `notifications`, hak akses monitoring, dan kunci multi-penerima:
   ```powershell
   psql -U postgres -d praktikum_backend -f migrations/008_outbox.sql
   psql -U postgres -d praktikum_backend -f migrations/009_notification_multi.sql
   ```
3. Salin berkas lingkungan dan konfigurasikan variabel Redis / Worker:
   ```powershell
   cd modul11/latihan-fiber
   Copy-Item .env.example .env
   ```
   Pastikan variabel berikut telah disesuaikan pada `.env`:
   ```env
   REDIS_ADDR=localhost:6379
   REDIS_PASSWORD=
   REDIS_DB=0
   WORKER_CONCURRENCY=5
   RELAY_INTERVAL_MS=1000
   RELAY_BATCH=100
   MAILER_DELAY_MS=1500
   MAILER_FAIL_EVERY=0
   ```

### 2. Kompilasi & Pengujian Unit
Pastikan seluruh paket Go lolos kompilasi dan lulus seluruh unit test:
```powershell
cd modul11/latihan-fiber
go test ./...
go build ./...
```

### 3. Menjalankan Layanan (Dual-Role Architecture)
Jalankan dua proses terpisah pada dua terminal PowerShell:

```powershell
# Terminal 1 — Menjalankan HTTP API Server & Outbox Relay (Port 3000)
cd modul11/latihan-fiber
go run . -role=api

# Terminal 2 — Menjalankan Background Worker Daemon
cd modul11/latihan-fiber
go run . -role=worker
```

### 4. Skenario Pengujian Pembuktian Keandalan (Uji Bagian C & D.2)
- **C.1 (Normal Flow):** Lakukan pendaftaran KRS (`POST /courses/2/enroll`), pantau log API (`outbox_inserted`), relay (`relay_success`), dan worker (`notification_sent`), serta pastikan file `logs/mail.log` mencatat email dengan jeda 1,5 detik.
- **C.2 (Downtime Redis):** Hentikan layanan Memurai (`Stop-Service Memurai`), lakukan pendaftaran KRS. API tetap merespons `201 Created` dan baris tersimpan aman di `outbox`. Saat Memurai dinyalakan kembali (`Start-Service Memurai`), relay otomatis mempublikasikan event tanpa ada notifikasi yang hilang.
- **C.3 (Transient Error & Retry):** Set `MAILER_FAIL_EVERY=3`, jalankan worker. Email yang gagal akan dibatalkan transaksinya dan dijadwalkan ulang oleh Asynq hingga sukses pada retry berikutnya.
- **C.4 (Permanent Error & DLQ):** Kirim notifikasi ke akun beralamat `.invalid`. Worker mendeteksi kesalahan fatal dan memanggil `asynq.SkipRetry`, sehingga task langsung berstatus *archived*.
- **C.5 (Idempotency Redelivery):** Gunakan perkakas penguji redelivery untuk mengirim salinan task yang sama:
  ```powershell
  go run ./tools/redeliver -outbox <ID_EVENT> -copies 3
  ```
  Worker mendeteksi konflik duplikasi pada tabel `notifications` dan tidak mengirimkan email ganda ke mahasiswa.
- **D.2 (Fan-Out Broadcast Kuota):** Admin memperbarui kuota kelas yang memiliki banyak peserta. Seluruh mahasiswa menerima email pemberitahuan perubahan kuota secara terisolasi tanpa saling mengganggu.
