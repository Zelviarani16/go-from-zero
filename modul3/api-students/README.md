# api-students (Pertemuan 3 — PostgreSQL & Repository Pattern)

Kelanjutan dari tugas mandiri pertemuan 2: data mahasiswa yang tadinya
hidup di memori sekarang tersimpan permanen di PostgreSQL lewat pola
repository. Seluruh perilaku HTTP-nya sama seperti pertemuan 2, yang
berubah hanya tempat datanya disimpan.

## Struktur Berkas

```
api-students/
├── app/
│   ├── model/
│   │   └── student.go        # struct entitas, request, respons, ListQuery.Offset()
│   └── repository/
│       └── student_repository.go   # kontrak StudentRepository + implementasi Postgres
├── config/
│   └── env.go                 # pemuat variabel environment
├── database/
│   └── postgres.go            # connection pool + Ping saat startup
├── migrations/
│   └── 001_create_students.sql
├── .env                        # kredensial lokal — JANGAN commit
├── .env.example                 # contoh isian, ini yang di-commit
├── main.go                     # perakitan: pool -> repository -> handler, dan route
├── handler.go                  # StudentHandler (method, bukan fungsi berdiri sendiri)
├── helper.go                   # amplop respons, parseListQuery, reqCtx
└── README.md
```

## Menyiapkan Basis Data dari Nol

```bash
# 1. Buat database kosong
psql -U postgres -c "CREATE DATABASE db_api_students;"

# 2. Jalankan migrasi
psql -U postgres -d db_api_students -f migrations/001_create_students.sql

# 3. Salin .env.example jadi .env, isi kata sandi Postgres Anda
cp .env.example .env
```

## Variabel Environment

| Variabel | Kegunaan | Contoh |
|---|---|---|
| `APP_PORT` | Port server Fiber | `3001` |
| `DB_HOST` | Host PostgreSQL | `localhost` |
| `DB_PORT` | Port PostgreSQL | `5432` |
| `DB_USER` | Nama pengguna basis data | `postgres` |
| `DB_PASSWORD` | Kata sandi basis data | *(isi sendiri, jangan commit)* |
| `DB_NAME` | Nama database | `db_api_students` |
| `DB_SSLMODE` | Mode SSL koneksi | `disable` (lokal saja; jangan dipakai di server sungguhan) |
| `DB_MAX_CONNS` | Batas atas connection pool | `10` |

## Menjalankan

```bash
go mod tidy
go run .
# server di http://localhost:3001, otomatis Ping ke database saat start
```

## Skema Tabel

```sql
CREATE TABLE IF NOT EXISTS students (
    id SERIAL PRIMARY KEY,
    nim VARCHAR(20) NOT NULL,
    name VARCHAR(100) NOT NULL,
    grade NUMERIC(3, 2) NOT NULL DEFAULT 0 CHECK (grade >= 0 AND grade <= 4),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS students_nim_key ON students (nim);
CREATE INDEX IF NOT EXISTS students_grade_idx ON students (grade);
```

**Kenapa keunikan NIM dijaga di basis data, bukan cuma di kode Go:**
pemeriksaan manual ("SELECT dulu, baru INSERT kalau belum ada") punya celah
race condition — dua permintaan POST dengan NIM sama yang datang nyaris
bersamaan bisa lolos pemeriksaan sebelum salah satunya sempat menyimpan.
`UNIQUE INDEX` di basis data tidak punya celah itu, karena PostgreSQL
sendiri yang memutuskan siapa yang lebih dulu — pelanggarannya
diterjemahkan repository menjadi `ErrDuplicate`, lalu handler
menerjemahkannya lagi menjadi status 409.

**Kenapa ada indeks tambahan pada `grade`:** endpoint daftar mendukung
filter rentang nilai (`?min_grade=&max_grade=`). Tanpa indeks, PostgreSQL
harus memindai seluruh tabel setiap kali filter ini dipakai; dengan
indeks btree pada `grade`, pencarian rentang jauh lebih cepat begitu
jumlah baris membesar.

## Bentuk Respons Baku

```jsonc
{ "success": true, "message": "...", "data": { ... } }
{ "success": true, "message": "...", "data": [ ... ], "meta": { "page":1,"limit":10,"total":3,"total_pages":1 } }
{ "success": false, "message": "mahasiswa tidak ditemukan" }
{ "success": false, "message": "validasi gagal", "errors": { "grade": "harus di antara 0 dan 4" } }
```

## Kontrak API

| Metode | Endpoint | Parameter | Contoh Body | Status Mungkin | Contoh Respons |
|---|---|---|---|---|---|
| GET | `/api/v1/health` | — | — | 200, 503 | `{"success":true,"message":"server dan database berjalan"}` |
| GET | `/api/v1/students` | `page`, `limit` (maks 50), `search` (nama, ILIKE), `sort` (`id`\|`nim`\|`name`\|`grade`\|`created_at`), `order`, `is_active`, `min_grade`, `max_grade` | — | 200 | lihat contoh amplop daftar di atas |
| GET | `/api/v1/students/:id` | `id` (int) | — | 200, 400, 404 | `{"success":true,"message":"mahasiswa ditemukan","data":{...}}` |
| POST | `/api/v1/students` | Header `Content-Type: application/json` wajib | `{"nim":"434241018","name":"Zelvia Rani","grade":3.8}` | 201 (`Location`), 400, 409, 415, 422 | `{"success":true,"message":"mahasiswa berhasil dibuat","data":{...}}` |
| PUT | `/api/v1/students/:id` | Seluruh field wajib (kecuali NIM, tidak bisa diganti) | `{"name":"...","grade":4.0,"is_active":true}` | 200, 400, 404, 415, 422 | `{"success":true,"message":"mahasiswa berhasil diganti seluruhnya","data":{...}}` |
| PATCH | `/api/v1/students/:id` | Kirim field yang ingin diubah saja | `{"grade":3.99}` | 200, 400, 404, 415, 422 | `{"success":true,"message":"mahasiswa berhasil diperbarui sebagian","data":{...}}` |
| DELETE | `/api/v1/students/:id` | `id` | — | 204, 400, 404 | *(tanpa body)* |

## Batas Atas `limit`

Dipatok 50 (bukan 100 seperti `latihan-fiber`) karena skala data
mahasiswa per kelas/angkatan jauh lebih kecil daripada tabel pengguna
umum — batas atas yang wajar mengikuti skala datanya.

## Query di Sisi Basis Data

Penyaringan (`WHERE` + parameter `$1,$2,...`), pencarian (`ILIKE`),
pengurutan (`ORDER BY` dengan daftar putih kolom di `kolomUrut`), dan
paginasi (`LIMIT`/`OFFSET`) seluruhnya dikerjakan di PostgreSQL, bukan
di Go — persis pola `latihan-fiber` pertemuan 3. `meta.total` dihitung
lewat `SELECT COUNT(*)` terpisah dengan syarat penyaringan yang sama.
