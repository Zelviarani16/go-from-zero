# SIAKAD Mini API

SIAKAD Mini adalah sebuah RESTful API untuk layanan akademik sederhana yang mengelola data mahasiswa, mata kuliah, dan Kartu Rencana Studi (KRS). 

Proyek ini mengimplementasikan prinsip **Clean Architecture**, autentikasi **JWT**, Role-Based Access Control (**RBAC**), **Transaction**, dan pencegahan *race condition* menggunakan **Row Locking**.

## Teknologi yang Digunakan

- **Bahasa:** Go 1.22
- **Framework HTTP:** Fiber v2.52.5
- **Database:** PostgreSQL
- **Driver Database:** `pgx` v5
- **Autentikasi:** JWT (JSON Web Token) dengan metode HS256
- **Keamanan Sandi:** `bcrypt`
- **Validasi:** `go-playground/validator/v10`
- **Logging:** `log/slog` dengan rotasi via `lumberjack`

## Fitur Utama

- **Otorisasi Terpusat:** Dua peran pengguna (`admin` dan `mahasiswa`) dengan kontrol akses ketat pada setiap endpoint.
- **Transaksi Basis Data:** Integritas data terjaga dengan menggunakan transaksi SQL (contoh: pembuatan entitas user dan student dilakukan secara bersamaan).
- **Concurrency Control:** Pencegahan *race condition* pada pengambilan kuota mata kuliah dengan teknik *row locking* (`SELECT ... FOR UPDATE`).
- **Aturan Bisnis Dinamis:** Batas SKS yang dapat diambil secara dinamis dihitung berdasarkan IPK terakhir mahasiswa.
- **Soft Deletion:** Pengamanan data historis dengan *soft delete* yang terintegrasi penuh ke mekanisme autentikasi (akun mahasiswa yang dihapus tidak dapat login kembali).
- **Rate Limiting & Security Headers:** Limitasi percobaan login untuk menghindari serangan *brute force*, didukung perlindungan CORS dan Helmet.

## Cara Menjalankan Aplikasi

### Prasyarat
- Go 1.22+ terinstal
- PostgreSQL berjalan lokal atau via Docker

### 1. Persiapan Konfigurasi
Salin file `.env.example` menjadi `.env` lalu sesuaikan konfigurasi koneksi database Anda:
```bash
cp .env.example .env
```
Contoh isi `.env`:
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=rahasia
DB_NAME=siakad_mini
DB_SSLMODE=disable

JWT_SECRET=rahasia_super_aman_minimal_32_karakter
JWT_ACCESS_TTL_MINUTES=15
APP_PORT=3002
```

### 2. Migrasi Database
Buat database `siakad_mini` di PostgreSQL, lalu jalankan file SQL di dalam folder `migrations/` secara berurutan:
- `001_create_users.sql`
- `002_create_students.sql`
- `003_create_courses.sql`
- `004_create_enrollments.sql`

### 3. Mengisi Data Awal (Seeding)
Program menyediakan seeder untuk langsung mengisi data 1 admin, 20 mahasiswa dengan berbagai variasi IPK, dan 10 mata kuliah:
```bash
go run ./cmd/seed
```
*Catatan: Password seluruh akun mahasiswa adalah NIM masing-masing.*

### 4. Menjalankan Server
```bash
go run main.go
```
Server akan aktif secara lokal, default pada `http://localhost:3002`.

## Daftar Endpoint (API)

Seluruh endpoint diawali dengan base path `/api/v1`.

### Autentikasi
- `POST /auth/login` — Login (mendapatkan access token)
- `GET /auth/me` — Melihat detail profil (wajib token)

### Mahasiswa (Students)
- `GET /students` — Daftar mahasiswa beserta filter/search (Admin)
- `POST /students` — Tambah data mahasiswa dan akun login (Admin)
- `GET /students/:id` — Detail mahasiswa dan KRS (Admin / Mahasiswa ybs)
- `PUT /students/:id` — Perbarui data mahasiswa (Admin)
- `DELETE /students/:id` — Hapus data mahasiswa secara *soft delete* (Admin)

### Mata Kuliah (Courses)
- `GET /courses` — Daftar mata kuliah dan perhitungan sisa kuota (Semua)

### Kartu Rencana Studi (Enrollments)
- `POST /enrollments` — Mengambil mata kuliah ke dalam KRS (Mahasiswa)
- `DELETE /enrollments/:id` — Membatalkan pengambilan mata kuliah (Mahasiswa ybs)
