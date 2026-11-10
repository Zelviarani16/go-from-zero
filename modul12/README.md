# Modul 12 — Testing, API Documentation (Swagger), dan Docker Deployment

> Pertemuan 12 | Unit & Integration Test, Test Double, Coverage, Mutation Testing, OpenAPI dengan swaggo, Multi-stage Docker Build, dan Docker Compose

---

Modul 12 melanjutkan layanan KRS yang telah dibangun pada modul-modul sebelumnya (Clean Architecture, Fiber, PostgreSQL ACID Transactions, JWT, RBAC, MongoDB, dan Background Jobs dengan Asynq). Tidak ada aturan bisnis baru pada modul ini. Fokusnya adalah tiga hal yang membuat sebuah layanan layak diserahkan kepada orang lain: **dibuktikan benar dengan test**, **dijelaskan lewat dokumentasi yang dihasilkan dari kode**, dan **dapat dijalankan di komputer mana pun dengan satu perintah**.

Prinsip fundamental pada pertemuan ini: **test yang hijau belum membuktikan apa pun sebelum kita tahu bahwa test itu akan merah ketika kodenya rusak**. Sejak Modul 9, kebenaran KRS (kuota, batas 24 SKS, rollback) hanya diperiksa dengan Postman yang dijalankan tangan. Modul ini memindahkan pemeriksaan itu menjadi test otomatis yang dapat diulang, lalu menguji kualitas test itu sendiri dengan mutation testing:

- **`latihan-fiber`**: Unit test aturan murni, test double (fake repository), component test endpoint dengan `app.Test`, white-box test, integration test terhadap PostgreSQL asli (`TestMain`, build tag `integration`), uji konkurensi batas SKS, dokumentasi Swagger (20 path), `Dockerfile` multi-stage, dan `docker-compose.yml` untuk lima service. Tugas mandiri D.2 menambah test untuk swap ke kelas penuh dan drop, dan D.3 melengkapi dokumentasi API.

---

## Tujuan Pembelajaran

Setelah menyelesaikan modul ini, mahasiswa diharapkan mampu:

1. **Menulis Unit Test Table-Driven:** Menguji aturan murni (batas SKS, tukar kelas, normalisasi tag, pesan notifikasi) dengan `t.Run`, tanpa database dan tanpa Fiber.
2. **Menggunakan Test Double:** Membuat fake repository dengan *embedding interface* dan *compile-time assertion* (`var _ repository.X = (*fake)(nil)`), sehingga fake yang menyimpang dari interface langsung ditolak compiler.
3. **Menulis Component Test Endpoint:** Menguji handler, middleware, dan error handler asli lewat `app.Test(req, -1)` tanpa membuka port jaringan.
4. **Menulis Integration Test terhadap Database Asli:** Memakai `TestMain`, build tag `//go:build integration`, database khusus `praktikum_backend_test` dengan pengaman akhiran `_test`, `t.Cleanup`, dan uji konkurensi yang benar-benar serentak.
5. **Mengukur Kualitas Test:** Menjalankan `-shuffle=on -count=5`, `-cover`, `-race`, dan **mutation testing manual** (T5–T7) untuk menemukan test yang hijau tetapi tidak menjaga apa pun.
6. **Membedakan Error Terbungkus:** Memakai `errors.Is` untuk error hasil `fmt.Errorf("%w", ...)`, bukan perbandingan `==`.
7. **Menghasilkan Dokumentasi API dari Kode:** Memakai swaggo/swag (`go tool swag init`), anotasi `@Router`, tipe response bernama (bukan `fiber.Map`), skema keamanan `BearerAuth`, dan Swagger UI yang dikendalikan `SWAGGER_ENABLED`.
8. **Membangun Image Docker yang Aman:** Multi-stage build, user non-root, `.dockerignore` yang mengecualikan `.env`, dan layer cache untuk dependensi.
9. **Menjalankan Sistem Multi-Service dengan Docker Compose:** API, worker, PostgreSQL, MongoDB, dan Redis dengan `healthcheck`, `depends_on: condition: service_healthy`, volume, dan `${VAR:?pesan}` agar compose menolak jalan tanpa secret.

---

## Struktur Proyek

```text
modul12/
├── README.md                                    # Dokumentasi panduan Modul 12 (berkas ini)
└── latihan-fiber/                               # Proyek Layanan KRS + Test + Swagger + Docker
    ├── app/
    │   ├── model/                               # notification.go, course.go (+MyCourses), review.go (+ReviewPage), auth.go (+MeResponse)
    │   ├── repository/                          # OutboxRepository, NotificationRepository, CourseRepository, DBTX
    │   └── service/                             # Service, aturan murni, dan seluruh *_test.go (unit, fake, component, white-box, worker)
    ├── config/                                  # Environment loader, logger
    ├── database/                                # Koneksi postgres.go & mongo.go
    ├── docs/                                    # docs.go, swagger.json, swagger.yaml (hasil go tool swag init, di-commit)
    ├── helper/                                  # Error, validator, security
    ├── middleware/                              # JWT authentication & RBAC authorization
    ├── migrations/                              # DDL skema PostgreSQL 001-008 (008 outbox & notifications)
    ├── route/                                   # Registrasi rute REST API + route /swagger/*
    ├── scripts/                                 # Skrip SQL pembantu
    ├── tests/integration/                       # TestMain, test repository, endpoint KRS, swap, drop
    ├── tools/                                   # loadtest
    ├── .dockerignore                            # Mengecualikan .env, .env.*, .git, logs/
    ├── .env.example                             # Contoh konfigurasi (+REDIS_ADDR, SWAGGER_ENABLED)
    ├── .env.test.example                        # Contoh konfigurasi database test (salin menjadi .env.test)
    ├── Dockerfile                               # Multi-stage: golang:1.26-alpine -> alpine:3.24, user non-root
    ├── docker-compose.yml                       # api, worker, postgres, mongo, redis
    └── main.go                                  # Flag -role=api|worker, info umum Swagger, import docs
```

---

## Arsitektur Komponen

| Komponen | Teknologi / Berkas | Peran dan Tanggung Jawab Arsitektural |
|---|---|---|
| **API Server** | Fiber (`main.go -role=api`) | Melayani HTTP di container port 3000 (dipetakan ke port host **8080**); satu-satunya service yang membuka port ke host. |
| **Background Worker** | Asynq (`main.go -role=worker`) | Biner yang sama dengan API, dijalankan dengan flag lain; mengirim notifikasi dari antrean Redis. |
| **Relational Store** | PostgreSQL 16 (`praktikum_backend`) | Data operasional; migrasi `migrations/*.sql` dipasang ke `docker-entrypoint-initdb.d` (hanya berjalan saat volume masih kosong). |
| **Document Store** | MongoDB 9.0 | Ulasan kelas; hanya dapat dihubungi dari dalam jaringan compose. |
| **Message Broker** | Redis 7.4 (`--appendonly yes`) | Antrean Asynq; hanya dapat dihubungi dari dalam jaringan compose. |
| **Database Test** | PostgreSQL (`praktikum_backend_test`) | Dipakai integration test; `TestMain` menolak berjalan bila nama database tidak berakhiran `_test`. |
| **Dokumentasi** | swaggo/swag v1.16.6, gofiber/swagger v1.1.1 | `docs/` dihasilkan dari anotasi; UI di `/swagger/index.html` hanya aktif bila `SWAGGER_ENABLED=true`. |

---

## Pemetaan Tujuan Pembelajaran ke Implementasi

| # | Konsep / Materi | Lokasi Berkas & Fungsi Kunci | Implementasi Konkret di `latihan-fiber` |
|---|---|---|---|
| 1 | Unit test table-driven | `app/service/course_rules_test.go`, `review_rules_test.go`, `notification_rules_test.go` | `TestWithinCreditLimit` dengan baris batas `{taken: 21, adding: 3, want: true}`. |
| 2 | Test double | `app/service/fakes_test.go` | `fakeReviewRepo` dan `fakeCourseRepo` dengan embedding interface dan compile-time assertion. |
| 3 | Component test | `app/service/review_service_test.go` | `newTestEnv` membuat fake baru per test; `app.Test` dengan middleware dan error handler asli. |
| 4 | White-box test | `app/service/review_errors_test.go` (`package service`) | Menguji `translateReviewError` yang tidak di-export. |
| 5 | Worker idempoten & `SkipRetry` | `app/service/notification_worker_test.go` | `errors.Is(err, asynq.SkipRetry)` untuk kegagalan permanen. |
| 6 | Database test | `tests/integration/main_test.go` | `TestMain`: `dsn == ""` melewati test, `MaxConns = 20`, migrasi otomatis, `pool, err = ...`. |
| 7 | Integration test repository | `tests/integration/course_repository_test.go` | Kuota, `UNIQUE`, rollback transaction, klaim notifikasi sekali. |
| 8 | Integration test endpoint | `tests/integration/enroll_api_test.go`, `api_helpers_test.go` | Outbox hanya terisi saat sukses; uji konkurensi batas 24 SKS. |
| 9 | Mutation testing | T5, T6, T7 (lihat bagian Skenario Pengujian) | Mengubah kode produksi lalu memastikan test tertentu **merah**. |
| 10 | Tipe response bernama | `app/model/course.go`, `review.go`, `auth.go` | `MyCourses`, `ReviewPage`, `MeResponse` menggantikan `fiber.Map`. |
| 11 | Anotasi & Swagger UI | `main.go`, `app/service/*_service.go`, `route/route.go` | `@Router /courses/{id}/enroll [post]`, `model.WebResponse{data=model.Course}`, `BearerAuth`. |
| 12 | Image multi-stage | `Dockerfile`, `.dockerignore` | `CGO_ENABLED=0`, `-ldflags="-s -w"`, `USER app`, `.env` tidak ikut build. |
| 13 | Orkestrasi | `docker-compose.yml` | Lima service, `healthcheck`, `depends_on: service_healthy`, tiga volume. |
| 14 | Tugas D.2 | `tests/integration/swap_drop_api_test.go` | `TestSwapEndpoint_TargetFull_KeepsOldClass` dan `TestDropEndpoint_Success`. |

---

## Landasan Arsitektur & Konsep Kunci

### 1. Coverage Bukan Bukti Kualitas
Coverage hanya mencatat apakah sebuah baris **dijalankan**, bukan apakah hasilnya **diperiksa dengan teliti**. `WithinCreditLimit` sudah 100% karena fungsinya satu baris, tetapi bila semua skenario berada jauh dari batas 24 SKS, mengganti `<=` menjadi `<` tidak mengubah hasil skenario mana pun, sehingga test tetap hijau padahal kode salah. Solusinya adalah **mutation testing**: ubah kode produksi secara sengaja (satu *mutan*), lalu pastikan ada test yang merah. Mutan yang membuat semua test tetap hijau disebut *selamat*, dan itu tanda test kurang tajam.

### 2. Piramida Test dan Batas Masing-masing Lapisan

| Lapisan | Menguji apa | Alat | Tidak dapat membuktikan |
|---|---|---|---|
| Unit test (aturan murni) | Batas SKS, tukar kelas, normalisasi tag, `BuildMessage` | `go test`, `t.Run` | Perilaku database dan HTTP |
| Component test (fake) | Status endpoint, middleware, error handler | `app.Test`, `fakeReviewRepo` | `FOR UPDATE`, `UNIQUE`, rollback, atomisitas MongoDB |
| White-box test | `translateReviewError` | `package service`, `errors.As` | Pemakaian oleh handler |
| Integration test | Kuota, `UNIQUE`, rollback outbox, klaim sekali, batas SKS serentak | `TestMain`, build tag, database `_test` | Perilaku di dalam container |
| Mutation test | Apakah test benar-benar gagal bila kode dirusak | T5, T6, T7, mutation D.2 | Kerusakan yang tidak terpikirkan |

Jaminan database (kuota, `UNIQUE`, rollback, `FOR UPDATE`) hanya dapat dibuktikan terhadap PostgreSQL asli. Fake hanya meniru kontrak, bukan jaminan itu.

### 3. Error Terbungkus: `errors.Is`, Bukan `==`
Worker membungkus kegagalan permanen dengan `fmt.Errorf("%w: %w", err, asynq.SkipRetry)`. Error terbungkus **tidak sama** dengan error aslinya, sehingga perbandingan `err != asynq.SkipRetry` selalu salah. Pemeriksaan yang benar:

```go
if !errors.Is(err, asynq.SkipRetry) {
    t.Errorf("error = %v, seharusnya membungkus asynq.SkipRetry", err)
}
```

### 4. Dokumentasi Dihasilkan dari Kode
`swag` tidak dapat menjelaskan `fiber.Map` karena map tidak punya nama dan bentuk tetap. Response diberi tipe bernama (JSON-nya tidak berubah), lalu anotasi ditulis di atas method service:

```go
// Enroll godoc
// @Summary  Daftar ke kelas
// @Tags     courses
// @Security BearerAuth
// @Param    id path int true "ID kelas"
// @Success  201 {object} model.WebResponse{data=model.Course}
// @Router   /courses/{id}/enroll [post]
```

Folder `docs/` **wajib di-commit** karena `docker build` tidak menjalankan `swag`. Setiap kali anotasi berubah, jalankan `go tool swag init` lagi. Swagger UI hanya dipasang bila `SWAGGER_ENABLED=true` (bawaan `false`), karena dokumentasi lengkap di server publik adalah peta gratis bagi penyerang.

### 5. Multi-stage Build dan Aturan Keamanan Image

- **Tahap build** (`golang:1.26-alpine`) hanya untuk kompilasi. `go.mod` dan `go.sum` disalin lebih dulu dan `go mod download` dijalankan sendiri, sehingga layer dependensi masuk cache dan hanya dibangun ulang saat dependensi berubah.
- **Tahap runtime** (`alpine:3.24`) hanya memuat satu binary statis (`CGO_ENABLED=0`, `-ldflags="-s -w"`), tanpa compiler dan tanpa source.
- Proses berjalan sebagai **user `app`, bukan root**. Bila ada celah di aplikasi, penyerang hanya mendapat hak user biasa.
- `.dockerignore` membuang `.env` dan `.env.*`, sehingga secret tidak pernah masuk ke layer image mana pun.

### 6. Compose: "Container Jalan" Belum Berarti "Siap"
PostgreSQL butuh beberapa detik sebelum menerima koneksi. Karena itu setiap database punya `healthcheck`, dan `api` serta `worker` memakai `depends_on` dengan `condition: service_healthy`. Variabel rahasia ditulis `${JWT_SECRET:?JWT_SECRET wajib diisi di .env}` sehingga `docker compose` **menolak berjalan** bila secret kosong, bukan diam-diam memakai nilai bawaan yang lemah. Hanya `api` yang membuka port (`8080:3000`); PostgreSQL, MongoDB, dan Redis tidak dapat dijangkau dari luar jaringan compose.

---

## Alur dari Kode ke Container (Mermaid)

```mermaid
flowchart LR
    A[Anotasi di kode<br/>@Router, @Param, @Success] -->|go tool swag init| B[docs/<br/>docs.go, swagger.json, swagger.yaml]
    B -->|git commit| C[Repository]
    C -->|docker build| D[Image latihan-fiber:local<br/>multi-stage, user app]
    D -->|docker compose up -d --build| E{Compose}
    E --> F[api :8080 -> 3000]
    E --> G[worker]
    E --> H[(postgres 16)]
    E --> I[(mongo 9.0)]
    E --> J[(redis 7.4)]
    H -.service_healthy.-> F
    I -.service_healthy.-> F
    J -.service_healthy.-> F
    H -.service_healthy.-> G
    J -.service_healthy.-> G
```

---

## Sembilan Kesalahan pada Kode Test (B1) dan Solusinya

Terdapat 9 kesalahan yang ditanam pada kode test (2 ditolak compiler atau `go vet`, 7 muncul sebagai perilaku test). Berkas di repository ini adalah versi **yang sudah diperbaiki**.

| # | Jenis | Berkas & Lokasi | Gejala | Akar Masalah | Perbaikan |
|---|---|---|---|---|---|
| **B1-1** | Perilaku | `app/service/review_service_test.go`<br>`newTestEnv` | Hijau pada putaran pertama, merah pada `-shuffle=on -count=5` (jumlah ulasan 2, atau ulasan pertama dapat 409). | Seluruh test berbagi satu fake lewat variabel package `sharedReviews`. | `reviews := newFakeReviewRepo()` di dalam `newTestEnv`. |
| **B1-2** | Compiler | `app/service/review_errors_test.go` | `undefined: service.translateReviewError`; seluruh test di package ikut tidak berjalan. | Fungsi tidak di-export, sedangkan `package service_test` adalah black-box. | `package service` dan panggil langsung. |
| **B1-3** | Perilaku | `app/service/notification_worker_test.go`<br>`TestHandleSend_PermanentFailures` | Tiga subtes merah padahal worker sudah benar. | `err != asynq.SkipRetry` membandingkan error terbungkus. | `!errors.Is(err, asynq.SkipRetry)`. |
| **B1-4** | Perilaku | `tests/integration/main_test.go`<br>`TestMain` | `ok` dalam milidetik dengan nol baris `--- PASS` dan pesan "dilewati". | Kondisi terbalik (`dsn != ""`). | `if dsn == ""`. |
| **B1-5** | Perilaku | `tests/integration/main_test.go` | Test hijau, tetapi mutation T6 tidak membuatnya merah. | `cfg.MaxConns = 1` membuat request "serentak" dilayani bergantian. | `cfg.MaxConns = 20`. |
| **B1-6** | Perilaku | `tests/integration/main_test.go` | `panic: invalid memory address or nil pointer dereference`. | `pool, err := ...` membuat variabel lokal yang menutupi variabel package. | `pool, err = ...` (tanda `=`). |
| **B1-7** | Perilaku | `tests/integration/main_test.go`<br>`seedCourse` | Kelas tidak ditemukan (`ErrNotFound`), endpoint mendapat 404. | `defer` berjalan saat `seedCourse` selesai, bukan saat test selesai. | `t.Cleanup(...)`. |
| **B1-8** | Perilaku | `app/service/course_rules_test.go` | Coverage 100%, tetapi mutan `<=` menjadi `<` selamat. | Tidak ada skenario tepat di batas 24 SKS. | Tambah baris `{taken: 21, adding: 3, want: true}`. |
| **B1-9** | Compiler | `app/service/fakes_test.go` | `wrong type for method FindByCourse (have int, want model.ReviewQuery)`. | Tanda tangan fake tidak mengikuti interface repository. | `FindByCourse(_ context.Context, q model.ReviewQuery)`. |

---

## Daftar Endpoint REST API

Seluruh endpoint menggunakan awalan `/api/v1`. Setelah D.3, `swagger.json` memuat **20 path** (11 wajib + 9 tambahan).

| Tag | Path |
|---|---|
| `auth` | `/auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout`, `/auth/me` |
| `courses` | `/courses`, `/courses/mine`, `/courses/{id}`, `/courses/{id}/enroll`, `/enrollments/swap` |
| `reviews` | `/courses/{id}/reviews`, `/courses/{id}/reviews/summary`, `/reviews/{id}`, `/reviews/{id}/replies`, `/reviews/{id}/helpful` |
| `users` | `/users`, `/users/{id}`, `/users/{id}/role` |
| `notifications` | `/notifications/mine` |
| `admin` | `/admin/queue` (permission `queue:monitor`) |

Rute tambahan di luar dokumentasi: `GET /health` dan `/swagger/*` (hanya bila `SWAGGER_ENABLED=true`).

---

## Panduan Menjalankan & Verifikasi

### 1. Persiapan Lingkungan & Database

```powershell
cd modul12/latihan-fiber

go get github.com/hibiken/asynq
go get -tool github.com/swaggo/swag/cmd/swag@v1.16.6
go get github.com/gofiber/swagger@v1.1.1
go mod tidy
go tool swag --version
```

Buat database test dan jalankan migrasi 008 pada database utama:

```powershell
psql -U postgres -c "CREATE DATABASE praktikum_backend_test;"
psql -U postgres -d praktikum_backend -f migrations/008_outbox_notifications.sql
Copy-Item .env.test.example .env.test      # lalu sesuaikan password
Copy-Item .env.example .env
```

Pastikan `.env` berisi `REDIS_ADDR=localhost:6379` dan `SWAGGER_ENABLED=true`. Untuk Docker, `.env` **wajib** berisi `DB_PASSWORD` dan `JWT_SECRET`. Berkas `.env` dan `.env.test` tidak boleh di-commit.

### 2. Perintah Pengujian

| Tujuan | Perintah |
|---|---|
| Seluruh unit test (T1) | `go test -count=1 ./...` |
| Acak urutan, ulang 5 kali (T2) | `go test -shuffle=on -count=5 ./app/service/` |
| Coverage (T3) | `go test -coverprofile=coverage.out ./app/service/` lalu `go tool cover -func=coverage.out` |
| Integration test (T4) | `go test -tags=integration -count=1 -v ./tests/integration/` |
| Race detector | `go test -race -count=1 ./app/service/` (Windows membutuhkan gcc) |

Integration test memerlukan PostgreSQL menyala dan `.env.test` terisi. Hasil yang benar adalah delapan baris `--- PASS` tingkat atas (enam test modul + dua test D.2) tanpa pesan "dilewati".

### 3. Menjalankan Layanan

```powershell
# Mode lokal (dua terminal)
go tool swag init
go run . -role=api          # Terminal 1: http://localhost:3000/swagger/index.html
go run . -role=worker       # Terminal 2

# Mode Docker (seluruh sistem)
docker compose config       # validasi; menolak bila secret kosong
docker compose up -d --build
docker compose ps
docker compose logs -f api worker
```

Migrasi yang ditulis setelah volume dibuat tidak dijalankan otomatis oleh compose. Jalankan manual:

```powershell
docker compose exec -T postgres psql -U postgres -d praktikum_backend < migrations/009_xxx.sql
```

### 4. Skenario Pengujian Pembuktian (Uji Bagian C & D)

- **C.1 T5 (mutation batas SKS):** di `app/service/course_rules.go`, `WithinCreditLimit`, ganti `<=` menjadi `<`, lalu jalankan `go test -count=1 ./app/service/`. Test `TestWithinCreditLimit` subtes "tepat di batas 24 SKS" **harus merah**. Kembalikan kode (`git diff` harus kosong).
- **C.1 T6 (mutation lock):** di `app/repository/course_repository.go`, `LockStudent`, hapus ` FOR UPDATE`, lalu `go test -tags=integration -count=3 -run Concurrent ./tests/integration/`. `TestEnrollEndpoint_ConcurrentCreditLimit` **harus merah** pada ketiga pengulangan. Diulang tiga kali karena tanpa lock, pelanggaran bergantung pada waktu.
- **C.1 T7 (mutation klaim):** di `app/repository/notification_repository.go`, `Claim`, hapus baris `ON CONFLICT (outbox_id) DO NOTHING`, lalu `go test -tags=integration -count=1 -run Claim ./tests/integration/`. `TestClaim_OnlyOnce` **harus merah**.
- **C.2 (Swagger):** setelah `swag init` dan server berjalan, buka `/swagger/index.html`. Judul **API KRS Praktikum Backend Lanjut**; klik **Authorize** dengan `Bearer <token>`, maka `GET /courses` 200 dan tanpa Authorize 401. Dengan `SWAGGER_ENABLED=false`, alamat yang sama 404.
- **C.3 (Docker):** `docker compose ps` menampilkan lima service (api, postgres, mongo, redis `healthy`); `docker compose exec api whoami` mencetak `app`; `docker compose exec api ls -a /app` tidak memuat `.env` maupun source; `docker compose down` lalu `up -d` tidak menghapus akun dan KRS (volume bertahan).
- **D.2 (swap dan drop):** `TestSwapEndpoint_TargetFull_KeepsOldClass` memeriksa 409 `COURSE_FULL`, mahasiswa tetap di kelas asal, kuota tidak berubah, dan tidak ada event `enrollment.swapped`. `TestDropEndpoint_Success` memeriksa 204, `enrolled_count` turun dari 1 ke 0, dan satu event `enrollment.dropped`. Mutation: pada `Swap` ganti `repo := s.courses.WithTx(tx)` menjadi `repo := s.courses`; pada `Drop` ganti `repo.DecrementEnrolled` menjadi `repo.FindByID`. Masing-masing test harus merah.

