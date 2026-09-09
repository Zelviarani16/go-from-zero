# api-students (Pertemuan 4 — Clean Architecture)

Restrukturisasi dari tugas mandiri Pertemuan 3 — PostgreSQL & Repository Pattern.
Pada Pertemuan 4, kode yang sebelumnya berada dalam satu package `main`
(`handler.go` dan `helper.go`) dipecah ke dalam struktur berlapis sesuai
empat layer Clean Architecture.

**Tidak ada perubahan pada perilaku HTTP/API dari Pertemuan 3.**
Perubahan pada Pertemuan 4 berfokus pada pemisahan tanggung jawab, struktur
package, business rules, middleware, routing, dan logging.

---

## Struktur Berkas

```text
api-students/

├── app/
│   ├── model/
│   │   └── student.go
│   │       # entitas Student + struct request/response
│   │
│   ├── repository/
│   │   └── student_repository.go
│   │       # kontrak StudentRepository + implementasi PostgreSQL
│   │
│   └── service/
│       ├── student_rules.go
│       │   # business rules murni, tidak menyentuh Fiber
│       │
│       ├── student_rules_test.go
│       │   # unit test untuk business rules
│       │
│       └── student_service.go
│           # controller + pemanggil business rules
│
├── config/
│   ├── app.go
│   │   # perakitan aplikasi Fiber, middleware, dan route
│   │
│   ├── env.go
│   │   # pemuat variabel environment
│   │
│   └── logger.go
│       # logger slog + rotasi file
│
├── database/
│   └── postgres.go
│       # connection pool PostgreSQL
│
├── helper/
│   ├── response.go
│   │   # amplop response (Success, Fail, dan lainnya)
│   │
│   └── request.go
│       # RequestContext, ParamID, dan ParseListQuery
│
├── middleware/
│   └── middleware.go
│       # requestid, recover, helmet, cors, RequestLogger, RequireJSON
│
├── route/
│   └── route.go
│       # pendaftaran URL ke method StudentService
│
├── migrations/
│   └── 001_create_students.sql
│
├── logs/
│   # keluaran log, dirotasi otomatis dan tidak di-commit
│
├── .env
│   # kredensial lokal — JANGAN commit
│
├── .env.example
│   # contoh konfigurasi — di-commit
│
├── main.go
│   # urutan perakitan dependency + graceful shutdown
│
└── README.md
```

---

## Menyiapkan Basis Data dari Nol

### 1. Membuat database

```bash
psql -U postgres -c "CREATE DATABASE db_api_students;"
```

### 2. Menjalankan migration

```bash
psql -U postgres -d db_api_students -f migrations/001_create_students.sql
```

### 3. Membuat file `.env`

```bash
cp .env.example .env
```

Setelah itu isi `DB_PASSWORD` sesuai password PostgreSQL pada komputer lokal.

> Pada Windows PowerShell, jika perintah `cp` tidak digunakan, file `.env.example`
> dapat disalin secara manual menjadi `.env`.

---

## Variabel Environment

| Variabel | Kegunaan | Contoh |
|---|---|---|
| `APP_PORT` | Port server Fiber | `3001` |
| `DB_HOST` | Host PostgreSQL | `localhost` |
| `DB_PORT` | Port PostgreSQL | `5432` |
| `DB_USER` | Nama pengguna basis data | `postgres` |
| `DB_PASSWORD` | Kata sandi basis data | *(isi sendiri, jangan commit)* |
| `DB_NAME` | Nama database | `db_api_students` |
| `DB_SSLMODE` | Mode SSL koneksi | `disable` (lokal saja) |
| `DB_MAX_CONNS` | Batas atas connection pool | `10` |
| `LOG_LEVEL` | Level log | `debug` / `info` / `warn` / `error` |

Contoh konfigurasi lokal:

```env
APP_PORT=3001
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=isi_password_postgres
DB_NAME=db_api_students
DB_SSLMODE=disable
DB_MAX_CONNS=10
LOG_LEVEL=info
```

> File `.env` berisi kredensial lokal dan **tidak boleh di-commit**.
> Gunakan `.env.example` sebagai template konfigurasi.

---

## Menjalankan Aplikasi

Install atau merapikan dependency terlebih dahulu:

```bash
go mod tidy
```

Kemudian jalankan aplikasi:

```bash
go run .
```

Server berjalan pada:

```text
http://localhost:3001
```

Aplikasi menggunakan PostgreSQL sebagai database dan connection pool
untuk mengelola koneksi database.

Logger menulis log terstruktur JSON ke terminal sekaligus ke:

```text
logs/app.log
```

File log akan dirotasi secara otomatis sesuai konfigurasi logger.

---

## Menjalankan Unit Test

Unit test dijalankan menggunakan:

```bash
go test ./app/service/... -v
```

Unit test berada pada:

```text
app/service/student_rules_test.go
```

Tiga pengujian yang tersedia adalah:

- `TestCountTotalPages`
- `TestValidateCreate`
- `TestApplyPatch`

Ketiga pengujian tersebut menguji business rules yang ditulis sebagai
fungsi murni pada:

```text
app/service/student_rules.go
```

Pengujian tidak memerlukan:

- server Fiber
- koneksi PostgreSQL
- `fiber.Ctx`

Contoh hasil pengujian:

```text
=== RUN   TestCountTotalPages
--- PASS: TestCountTotalPages
=== RUN   TestValidateCreate
--- PASS: TestValidateCreate
=== RUN   TestApplyPatch
--- PASS: TestApplyPatch
PASS
ok      api-students/app/service
```

---

## Peta Arsitektur

Project ini menerapkan empat layer utama Clean Architecture.

| Layer Clean Architecture | Folder pada Proyek |
|---|---|
| 1. Entities | `app/model/` |
| 2. Use Cases | `app/service/student_rules.go` |
| 3. Interface Adapters | `app/repository/`, `helper/`, `app/service/student_service.go` |
| 4. Frameworks & Drivers | `config/`, `database/`, `middleware/`, `route/`, `logs/`, `main.go` |

### 1. Entities

Entity berada pada:

```text
app/model/
```

File tersebut berisi struktur data `Student` serta struct request dan response
yang digunakan oleh aplikasi.

### 2. Use Cases

Business rules ditempatkan pada:

```text
app/service/student_rules.go
```

Business rules dibuat sebagai fungsi murni sehingga tidak bergantung pada
Fiber maupun database.

Contoh business rules:

- `ValidateCreate`
- `ValidateReplace`
- `ApplyPatch`
- `IsEmptyPatch`
- `CountTotalPages`

### 3. Interface Adapters

Interface adapter terdiri dari:

```text
app/repository/
helper/
app/service/student_service.go
```

`repository` bertugas menjadi gateway menuju PostgreSQL.

`helper` menangani kebutuhan request dan response.

`student_service.go` menangani controller sekaligus memanggil business rules.

### 4. Frameworks & Drivers

Bagian ini terdiri dari:

```text
config/
database/
middleware/
route/
logs/
main.go
```

Bagian tersebut berhubungan dengan framework, database, konfigurasi,
middleware, routing, logging, dan proses menjalankan aplikasi.

---

## Arah Dependency

Secara umum arah dependency pada project adalah:

```text
route ───────► service ───────► repository ───────► model

middleware ──► helper ────────► model

config ──────► service
          ├──► route
          ├──► middleware
          └──► helper

database ────► config

main.go ─────► config
           ├─► database
           ├─► repository
           └─► service
```

### Catatan Pemisahan Layer

Pada implementasi ini, `student_service.go` secara sadar menggabungkan
peran controller dengan pemanggil use case sehingga file tersebut tetap
menggunakan Fiber.

Hal tersebut merupakan penyederhanaan implementasi.

Business rules murninya tetap dipisahkan pada:

```text
app/service/student_rules.go
```

File `student_rules.go` tidak mengimpor Fiber dan tidak mengakses database.

Dengan pemisahan tersebut, business rules dapat diuji secara langsung
menggunakan unit test tanpa menjalankan server maupun PostgreSQL.

---

## Skema Tabel

Struktur database menggunakan tabel `students`:

```sql
CREATE TABLE IF NOT EXISTS students (
    id SERIAL PRIMARY KEY,
    nim VARCHAR(20) NOT NULL,
    name VARCHAR(100) NOT NULL,
    grade NUMERIC(3, 2) NOT NULL DEFAULT 0 CHECK (grade >= 0 AND grade <= 4),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS students_nim_key
ON students (nim);

CREATE INDEX IF NOT EXISTS students_grade_idx
ON students (grade);
```

### Constraint dan Index

`students_nim_key` digunakan untuk menjaga agar NIM tidak boleh duplikat.

`students_grade_idx` merupakan index tambahan pada kolom `grade` untuk
mendukung kebutuhan pencarian berdasarkan rentang nilai.

Struktur tabel dan constraint tersebut dipertahankan dari implementasi
Pertemuan 3.

---

## Bentuk Respons Baku

### Response Berhasil

```json
{
  "success": true,
  "message": "...",
  "data": {
    "..."
  }
}
```

### Response Daftar Mahasiswa

```json
{
  "success": true,
  "message": "...",
  "data": [],
  "meta": {
    "page": 1,
    "limit": 10,
    "total": 3,
    "total_pages": 1
  }
}
```

### Data Tidak Ditemukan

```json
{
  "success": false,
  "message": "mahasiswa tidak ditemukan"
}
```

### Validasi Gagal

```json
{
  "success": false,
  "message": "validasi gagal",
  "errors": {
    "grade": "harus di antara 0 dan 4"
  }
}
```

---

## Kontrak API

| Metode | Endpoint | Parameter | Contoh Body | Status Mungkin |
|---|---|---|---|---|
| GET | `/api/v1/health` | — | — | 200, 503 |
| GET | `/api/v1/students` | `page`, `limit`, `search`, `sort`, `order`, `is_active`, `min_grade`, `max_grade` | — | 200 |
| GET | `/api/v1/students/:id` | `id` (int) | — | 200, 400, 404 |
| POST | `/api/v1/students` | `Content-Type: application/json` wajib | `{"nim":"434241018","name":"Zelvia","grade":3.8}` | 201, 400, 409, 415, 422 |
| PUT | `/api/v1/students/:id` | Seluruh field wajib kecuali NIM | `{"name":"...","grade":4.0,"is_active":true}` | 200, 400, 404, 415, 422 |
| PATCH | `/api/v1/students/:id` | Field yang ingin diubah | `{"grade":3.99}` | 200, 400, 404, 415, 422 |
| DELETE | `/api/v1/students/:id` | `id` | — | 204, 400, 404 |

### GET `/api/v1/students`

Endpoint daftar mahasiswa mendukung parameter:

| Parameter | Keterangan |
|---|---|
| `page` | Nomor halaman |
| `limit` | Jumlah data per halaman, maksimum 50 |
| `search` | Pencarian berdasarkan nama |
| `sort` | `id`, `nim`, `name`, `grade`, atau `created_at` |
| `order` | Urutan data |
| `is_active` | Filter status aktif |
| `min_grade` | Nilai minimum |
| `max_grade` | Nilai maksimum |

Penyaringan, pencarian, pengurutan, dan paginasi tetap dilakukan melalui
repository dan PostgreSQL seperti pada implementasi Pertemuan 3.

---

## Logger

Logger berada pada:

```text
config/logger.go
```

Logger menggunakan structured logging dengan `slog` dan menulis log ke:

```text
Terminal
logs/app.log
```

Setiap request HTTP dicatat melalui:

```text
middleware.RequestLogger
```

Informasi yang dicatat antara lain:

- `request_id`
- `method`
- `path`
- `status`
- `duration`
- `ip`

File log menggunakan mekanisme rotasi melalui `lumberjack`.

Direktori `logs/` tidak perlu di-commit ke repository.

---

## Pemeriksaan Kebocoran Layer

Pemeriksaan dilakukan untuk memastikan tanggung jawab antar-layer tidak
tercampur.

### 1. Import pada `app/repository`

Untuk memastikan repository tidak bergantung pada Fiber, jalankan:

```powershell
go list -deps ./app/repository | Select-String gofiber
```

Hasil yang diharapkan:

```text
Tidak ada output
```

Tidak adanya output menunjukkan bahwa dependency `gofiber` tidak ditemukan
pada dependency repository.

### 2. Kata `SELECT` / `INSERT` pada `app/service`

Pada PowerShell, jalankan:

```powershell
Get-ChildItem app/service -Recurse -File | Select-String -Pattern "SELECT|INSERT"
```

Hasil yang diharapkan:

```text
Tidak ada output
```

Hal tersebut menunjukkan bahwa business rules pada service tidak berisi
perintah SQL secara langsung.

### 3. Import pada `app/model`

Periksa file:

```text
app/model/student.go
```

dan file model lain yang digunakan.

Model hanya bertanggung jawab terhadap entity serta struct request/response
dan tidak mengakses database maupun Fiber.

### 4. Isi `main.go`

`main.go` hanya digunakan untuk proses perakitan dependency aplikasi dan
graceful shutdown.

Handler dan business rules tidak ditempatkan langsung di `main.go`.

### 5. Isi `route/route.go`

`route/route.go` bertugas mendaftarkan URL ke method pada `StudentService`.

Business rules dan validasi tidak ditempatkan langsung pada routing.

---

## Perbandingan Perilaku dengan Pertemuan 3

Tujuan utama restrukturisasi Pertemuan 4 adalah mempertahankan perilaku
HTTP/API yang sudah berjalan pada Pertemuan 3.

Perubahan utama terjadi pada struktur internal dan pembagian tanggung jawab
kode, bukan pada kontrak API.

| Skenario | Status P3 | Status P4 | Berubah? |
|---|---:|---:|---|
| GET `/api/v1/health` | 200 | 200 | Tidak |
| POST mahasiswa baru | 201 | 201 | Tidak |
| POST NIM duplikat | 409 | 409 | Tidak |
| POST dengan isian salah | 422 | 422 | Tidak |
| GET daftar dengan filter/paginasi | 200 | 200 | Tidak |
| DELETE dua kali dengan ID yang sama | 204 → 404 | 204 → 404 | Tidak |
| URL tidak dikenal | 404 | 404 | Tidak |

Perbandingan dilakukan dengan menjalankan kembali endpoint yang sama pada
Pertemuan 4 dan memastikan status HTTP serta perilaku response tetap sama
dengan Pertemuan 3.

---

## Contoh Pengujian URL Tidak Dikenal

Untuk membuktikan bahwa URL yang tidak terdaftar tetap menghasilkan status
`404`, dapat digunakan endpoint yang memang tidak tersedia.

Contoh:

```text
GET http://localhost:3001/api/v1/abc
```

Hasil yang diharapkan:

```text
404 Not Found
```

Pengujian tersebut digunakan sebagai bukti bahwa restrukturisasi routing
pada Pertemuan 4 tidak mengubah perilaku response terhadap URL yang tidak
dikenal.

---

## Kesimpulan

Pertemuan 4 melakukan restrukturisasi project `api-students` dari struktur
Pertemuan 3 menjadi struktur yang mengikuti Clean Architecture.

Perubahan utama meliputi:

1. Pemisahan entity ke `app/model/`.
2. Pemisahan business rules ke `app/service/student_rules.go`.
3. Pemisahan controller/service ke `app/service/student_service.go`.
4. Pemisahan repository pada `app/repository/`.
5. Pemisahan helper ke folder `helper/`.
6. Pemisahan middleware ke folder `middleware/`.
7. Pemisahan routing ke `route/`.
8. Penambahan logger terstruktur pada `config/logger.go`.
9. Penambahan unit test untuk business rules.
10. Pemisahan proses perakitan aplikasi pada `main.go`.

Meskipun struktur internal aplikasi berubah, kontrak dan perilaku HTTP tetap
dipertahankan agar kompatibel dengan implementasi Pertemuan 3.

---