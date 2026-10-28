# Modul 9 — Transactions dan Concurrency

> **Praktikum Pemrograman Backend Lanjut** | D4 Teknik Informatika – Fakultas Vokasi, Universitas Airlangga  
> Pertemuan 9 | Database Transactions, ACID Guarantees, Deadlock Prevention, Pessimistic & Optimistic Locking, dan Concurrency Testing

---

Modul 9 merupakan kelanjutan dari arsitektur REST API yang telah dibangun pada modul-modul sebelumnya (Clean Architecture, Autentikasi JWT, Otorisasi RBAC, dan Validasi Deklaratif).

Fokus utama Modul 9 adalah **mengamankan konsistensi dan integritas data ketika sistem menerima banyak request secara serentak (*high concurrency*)**. Pada skenario riil seperti **Sistem Rencana Studi (KRS Mahasiswa)** dan **Penetapan Pembimbing Tugas Akhir**, satu HTTP request melibatkan banyak penulisan SQL (*multi-statement transaction*). Tanpa kontrol konkurensi yang tepat, celah waktu antara pembacaan dan penulisan (*check-then-act*) akan memicu bencana data seperti **kelebihan kuota (*over-enrollment*)**, **kehilangan pembaruan (*lost update*)**, dan **kebuntuan proses (*deadlock*)**.

---

## Tujuan Pembelajaran

Setelah menyelesaikan modul ini, mahasiswa diharapkan mampu:

1. **Memahami Sifat ACID & Siklus Transaksi:** Mengelola *lifecycle* transaksi database (`BEGIN`, `COMMIT`, dan `ROLLBACK`) dengan aman menggunakan idiom Go `defer tx.Rollback(ctx)` agar tidak terjadi kebocoran koneksi (*idle in transaction*).
2. **Menerapkan Abstraksi `DBTX` & `TxManager`:** Memisahkan tanggung jawab transaksi di level *Service* (sebagai *unit of work*) tanpa merusak prinsip *Clean Architecture* dan keterpisahan tanggung jawab di *Repository*.
3. **Menggunakan UPDATE Bersyarat Atomik (*Atomic Conditional Update*):** Mencegah *race condition* perebutan kuota terbatas secara efisien langsung di level query RDBMS tanpa membutuhkan *lock* manual jangka panjang.
4. **Menerapkan *Pessimistic Locking* (`SELECT ... FOR UPDATE`):** Mengunci baris data secara eksklusif untuk melindungi validasi logika bisnis yang melibatkan agregasi di memori aplikasi (misal: pengecekan batas akumulasi SKS mahasiswa).
5. **Mencegah *Deadlock* dengan *Consistent Lock Ordering*:** Menerapkan pengurutan kunci data yang konsisten (misal urutan ID naik) saat dua atau lebih transaksi mengubah kumpulan *resource* yang sama secara bersamaan (seperti skenario *swap* kelas dan *switch* pembimbing).
6. **Menerapkan *Optimistic Locking* (Kolom `version`):** Mencegah tabrakan pembaruan data pada alur kerja interaksi panjang (seperti pembaruan kuota oleh admin via UI) tanpa menahan kunci database.
7. **Merancang & Mengeksekusi Uji Konkurensi (*Load Testing*):** Membuat *testing tool* menggunakan goroutine berpenghalang (*barrier pattern*) untuk membuktikan keandalan API di bawah beban konkurensi tinggi.

---

## Struktur Proyek

```text
modul9/
├── README.md               # Dokumentasi utama Modul 9 (berkas ini)
├── latihan-fiber/          # Subproyek 1: Sistem KRS Mahasiswa (Modul Utama)
│   ├── app/
│   │   ├── model/          # Model entitas (course.go, user.go, auth.go, cursor.go)
│   │   ├── repository/     # Abstraksi DBTX (dbtx.go), TxManager (tx.go), & CourseRepository
│   │   └── service/        # CourseService & aturan bisnis murni (course_rules.go)
│   ├── migrations/         # DDL skema courses, enrollments, permission, dan seeder load test
│   ├── tools/loadtest/     # Alat uji konkurensi (mode: crowd, credits, swap, check)
│   └── main.go
└── api-students/           # Subproyek 2: Dosen Pembimbing TA (Tugas Mandiri D.2)
    ├── app/
    │   ├── model/          # Model entitas (supervisor.go, student.go, user.go)
    │   ├── repository/     # Abstraksi DBTX, SupervisorTxManager, & SupervisorRepository
    │   └── service/        # SupervisorService (Assign, Switch, UpdateQuota)
    ├── migrations/         # DDL skema supervisors, supervisions, dan constraint kuota
    ├── tools/loadtest/     # Alat uji konkurensi khusus pembimbing TA
    └── main.go
```

### Perbandingan Subproyek

| Atribut | `latihan-fiber` | `api-students` |
|---|---|---|
| **Port Default** | `3000` | `3001` |
| **Database** | `praktikum_backend` | `db_api_students` |
| **Domain Kasus** | Kartu Rencana Studi (KRS) & Kelas | Dosen Pembimbing Tugas Akhir (TA) |
| **Operasi Kritis** | Pendaftaran (`enroll`), Pembatalan (`drop`), Tukar Kelas (`swap`) | Penetapan (`assign`), Ganti Pembimbing (`switch`) |
| **Mekanisme Kuota** | Atomic UPDATE + CHECK constraint | Atomic UPDATE + CHECK constraint |
| **Penguncian Pesimistik** | `LockStudent` (Cek batas 24 SKS) | `LockStudent` (Cek status pembimbing aktif) |
| **Pencegahan Deadlock** | `LockCourses` (urut ID secara ASC) | `LockSupervisors` (urut ID secara ASC) |
| **Penguncian Optimistik** | `PATCH /courses/:id` (`version`) | `PATCH /supervisors/:id` (`version`) |

---

## Pemetaan Tujuan Pembelajaran ke Implementasi

| # | Konsep / Tujuan | Implementasi di `latihan-fiber` | Implementasi di `api-students` |
|---|---|---|---|
| 1 | Sifat ACID & Rollback Otomatis | `app/repository/tx.go` — idiom `defer tx.Rollback(ctx)` | `app/repository/supervisor_tx.go` |
| 2 | Abstraksi DBTX & Clean Arch | `app/repository/dbtx.go` (`DBTX` interface) & `WithTx(tx)` | `app/repository/supervisor_repository.go` |
| 3 | Atomic Conditional UPDATE | `IncrementEnrolled`: `UPDATE courses SET enrolled_count = enrolled_count + 1 WHERE id = $1 AND enrolled_count < quota` | `IncrementSupervised`: `UPDATE supervisors SET supervised_count = ... WHERE id = $1 AND supervised_count < quota` |
| 4 | Pessimistic Locking | `LockStudent`: `SELECT id FROM users WHERE id = $1 FOR UPDATE` (validasi batas SKS) | `LockStudent`: `SELECT id FROM students WHERE id = $1 FOR UPDATE` |
| 5 | Deadlock Prevention (ASC Order) | `LockCourses`: `SELECT id FROM courses WHERE id = ANY($1) ORDER BY id FOR UPDATE` pada `/enrollments/swap` | `LockSupervisors`: `SELECT id FROM supervisors WHERE id = ANY($1) ORDER BY id FOR UPDATE` pada `/supervisions/switch` |
| 6 | Optimistic Locking | `UpdateQuota`: `UPDATE courses SET quota = $1, version = version + 1 WHERE id = $2 AND version = $3` | `UpdateQuota`: `UPDATE supervisors SET quota = $1, version = version + 1 WHERE id = $2 AND version = $3` |
| 7 | Concurrency Testing | `tools/loadtest/main.go` (uji crowd, credits, swap) | `tools/loadtest/main.go` (uji assign, double, switch) |

---

## Tiga Pilar Pengendalian Konkurensi

### 1. Atomic Conditional UPDATE (Perebutan Kuota)
Menghilangkan celah *time-of-check to time-of-use* (TOCTOU) dengan menggabungkan pengecekan kuota dan modifikasi data dalam satu *statement* SQL:
```sql
UPDATE courses 
SET enrolled_count = enrolled_count + 1 
WHERE id = $1 AND enrolled_count < quota 
RETURNING id, code, name, credits, quota, enrolled_count, version, created_at;
```
Bila kuota sudah penuh, baris yang diperbarui adalah 0 (`pgx.ErrNoRows`), sehingga aplikasi langsung mengembalikan respons `409 Conflict (COURSE_FULL)` tanpa merusak data.

### 2. Pessimistic Locking (Validasi Akumulasi SKS)
Ketika keputusan bisnis membutuhkan pembacaan beberapa baris data terlebih dahulu sebelum aksi penulisan, baris subjek dikunci secara eksklusif:
```sql
SELECT id FROM users WHERE id = $1 FOR UPDATE;
```
Request lain dari mahasiswa yang sama dipaksa menunggu hingga transaksi selesai, mencegah pelanggaran batas maksimal 24 SKS saat mahasiswa mengirim banyak request secara simultan.

### 3. Optimistic Locking (Pembaruan Kuota Admin)
Digunakan untuk operasi interaksi panjang di mana tabrakan jarang terjadi, tetapi data tidak boleh tertimpa tanpa sepengetahuan (*lost update*):
```sql
UPDATE courses 
SET quota = $1, version = version + 1 
WHERE id = $2 AND version = $3 AND $1 >= enrolled_count 
RETURNING id, code, name, credits, quota, enrolled_count, version, created_at;
```
Jika ada admin lain yang telah mengubah data terlebih dahulu, nomor versi di database telah berubah sehingga pembaruan ditolak dengan kode `409 Conflict (VERSION_CONFLICT)`.

---

## Alur Transaksi Pendaftaran KRS (Mermaid)

```mermaid
sequenceDiagram
    autonumber
    actor Mhs as Mahasiswa (Klien)
    participant Svc as CourseService
    participant TxM as TxManager
    participant Repo as CourseRepository (DBTX)
    participant DB as PostgreSQL

    Mhs->>Svc: POST /api/v1/courses/:id/enroll
    Svc->>TxM: WithTx(ctx, fn)
    TxM->>DB: BEGIN TRANSACTION
    Note over TxM: Pasang defer tx.Rollback(ctx)

    rect rgb(235, 245, 255)
        Note over Svc, DB: 1. Pessimistic Lock
        Svc->>Repo: LockStudent(userID)
        Repo->>DB: SELECT id FROM users WHERE id = $1 FOR UPDATE
        DB-->>Repo: Row terkunci (request lain antre)
    end

    rect rgb(245, 245, 235)
        Note over Svc, DB: 2. Validasi Batas 24 SKS
        Svc->>Repo: SumCredits(userID)
        Repo->>DB: SELECT SUM(credits) FROM enrollments ...
        DB-->>Repo: Total SKS aktif
        Svc->>Svc: WithinCreditLimit(taken, credits)
    end

    rect rgb(255, 245, 245)
        Note over Svc, DB: 3. UPDATE Bersyarat Atomik
        Svc->>Repo: IncrementEnrolled(courseID)
        Repo->>DB: UPDATE courses SET enrolled_count = enrolled_count + 1 WHERE ... AND enrolled_count < quota
        alt Kuota Penuh (0 rows updated)
            DB-->>Repo: ErrNoRows
            Repo-->>Svc: ErrCourseFull
            Svc-->>TxM: Return ErrCourseFull
            TxM->>DB: ROLLBACK
            Svc-->>Mhs: 409 Conflict (COURSE_FULL)
        else Kursi Didapatkan
            DB-->>Repo: Course Row Baru
        end
    end

    rect rgb(235, 255, 245)
        Note over Svc, DB: 4. Catat Relasi Pendaftaran
        Svc->>Repo: InsertEnrollment(courseID, userID)
        Repo->>DB: INSERT INTO enrollments (course_id, user_id) VALUES ($1, $2)
        alt Duplikasi (Unique Violation)
            DB-->>Repo: Error 23505
            Repo-->>Svc: ErrDuplicate
            TxM->>DB: ROLLBACK (otomatis batalkan Increment)
            Svc-->>Mhs: 409 Conflict (ALREADY_ENROLLED)
        else Sukses
            Svc-->>TxM: Return nil
            TxM->>DB: COMMIT TRANSACTION
            Svc-->>Mhs: 201 Created (Data Kursus & Sisa Kuota)
        end
    end
```

---

## Daftar Endpoint (API)

Seluruh endpoint diawali dengan base path `/api/v1`.

### 1. Subproyek `latihan-fiber` (Port 3000)

| Method | Endpoint | Hak Akses | Keterangan |
|---|---|---|---|
| `GET` | `/health` | Publik | Health check status server dan koneksi DB |
| `POST` | `/auth/register` | Publik | Pendaftaran akun pengguna baru |
| `POST` | `/auth/login` | Publik | Login & perolehan Access + Refresh Token (Rate Limit 5x/menit) |
| `POST` | `/auth/refresh` | Publik | Rotasi Access Token & Refresh Token |
| `POST` | `/auth/logout` | Publik | Pencabutan refresh token |
| `GET` | `/auth/me` | Login (JWT) | Detail profil pengguna yang sedang login |
| `GET` | `/users` | `user:list` | Daftar pengguna dengan cursor pagination |
| `GET` | `/courses` | Login (JWT) | Daftar seluruh kelas beserta sisa kuota |
| `GET` | `/courses/mine` | Login (JWT) | Daftar kelas yang diambil mahasiswa & total SKS |
| `GET` | `/courses/:id` | Login (JWT) | Detail informasi satu mata kuliah |
| `POST` | `/courses/:id/enroll` | Login (Mahasiswa) | Mendaftar kelas (transaksional, kuota, max 24 SKS) |
| `DELETE` | `/courses/:id/enroll` | Login (Mahasiswa) | Membatalkan pendaftaran kelas (*drop*) |
| `POST` | `/enrollments/swap` | Login (Mahasiswa) | Menukar kelas secara atomik & bebas deadlock |
| `PATCH` | `/courses/:id` | `course:manage` | Mengubah kuota kelas (Optimistic Locking via `version`) |

### 2. Subproyek `api-students` (Port 3001)

| Method | Endpoint | Hak Akses | Keterangan |
|---|---|---|---|
| `GET` | `/health` | Publik | Health check server dan koneksi database |
| `GET` | `/students` | `student:list` | Daftar seluruh data mahasiswa |
| `POST` | `/students` | `student:create` | Menambah data mahasiswa baru |
| `GET` | `/students/:id` | Pemilik / `student:read:any` | Detail satu mahasiswa |
| `PUT` | `/students/:id` | Pemilik / `student:update:any`| Pembaruan penuh data mahasiswa |
| `PATCH`| `/students/:id` | Pemilik / `student:update:any`| Pembaruan parsial (`omitnil`) |
| `DELETE`| `/students/:id`| `student:delete` | Menghapus data mahasiswa |
| `GET` | `/supervisors` | Login (JWT) | Daftar dosen pembimbing & kuota bimbingan |
| `GET` | `/supervisors/:id` | Login (JWT) | Detail dosen pembimbing & mahasiswa bimbingan |
| `POST` | `/supervisors/:id/assign` | `supervision:manage` | Menetapkan pembimbing untuk mahasiswa |
| `POST` | `/supervisions/switch` | `supervision:manage` | Mengganti dosen pembimbing (bebas deadlock) |
| `PATCH`| `/supervisors/:id` | `supervision:manage` | Mengubah kuota pembimbing (Optimistic Locking via `version`) |

---

## Cara Menjalankan

### Prasyarat
- Go 1.22+
- PostgreSQL 14+ berjalan lokal (default port: `5432`)

---

### Setup `latihan-fiber`

1. **Konfigurasi Lingkungan (`.env`):**
   ```bash
   cd latihan-fiber
   cp .env.example .env
   ```
   Sesuaikan `DB_PASSWORD` dan pastikan `DB_NAME=praktikum_backend`. Buat `JWT_SECRET` minimal 32 karakter.

2. **Migrasi Basis Data:**
   Jalankan file migrasi secara berurutan pada database `praktikum_backend`:
   ```bash
   psql -U postgres -d praktikum_backend -f migrations/001_create_users.sql
   psql -U postgres -d praktikum_backend -f migrations/002_auth.sql
   psql -U postgres -d praktikum_backend -f migrations/003_rbac.sql
   psql -U postgres -d praktikum_backend -f migrations/004_cursor_index.sql
   psql -U postgres -d praktikum_backend -f migrations/005_courses.sql
   psql -U postgres -d praktikum_backend -f migrations/006_seed_loadtest.sql
   ```

3. **Menjalankan Server:**
   ```bash
   go run .
   ```
   *Server aktif di: `http://localhost:3000`*

---

### Setup `api-students`

1. **Konfigurasi Lingkungan (`.env`):**
   ```bash
   cd api-students
   cp .env.example .env
   ```
   Sesuaikan `DB_PASSWORD` dan pastikan `DB_NAME=db_api_students`.

2. **Migrasi Basis Data:**
   Jalankan file migrasi secara berurutan pada database `db_api_students`:
   ```bash
   psql -U postgres -d db_api_students -f migrations/001_create_students.sql
   psql -U postgres -d db_api_students -f migrations/002_auth.sql
   psql -U postgres -d db_api_students -f migrations/003_rbac.sql
   psql -U postgres -d db_api_students -f migrations/004_student_permissions.sql
   psql -U postgres -d db_api_students -f migrations/005_cursor_index.sql
   psql -U postgres -d db_api_students -f migrations/006_supervisors.sql
   ```

3. **Menjalankan Server:**
   ```bash
   go run .
   ```
   *Server aktif di: `http://localhost:3001`*

---

## Pengujian Konkurensi (Load Testing)

Modul 9 menyertakan alat uji beban independen di dalam folder `tools/loadtest/` untuk mensimulasikan tembakan puluhan request serentak pada milidetik yang sama (*goroutine barrier pattern*).

> **Penting:** Server harus dalam keadaan berjalan di terminal terpisah sebelum menjalankan load test.

### Pengujian pada `latihan-fiber`
```bash
cd latihan-fiber

# 1. Uji Perebutan Kuota: 60 mahasiswa berebut kelas IF399 (kuota 5)
go run ./tools/loadtest -mode crowd

# 2. Uji Batas SKS: 10 mahasiswa mendaftar 12 kelas serentak (maksimal 24 SKS)
go run ./tools/loadtest -mode credits

# 3. Uji Swap Bebas Deadlock: 20 pasang mahasiswa tukar kelas berlawanan arah
go run ./tools/loadtest -mode swap

# 4. Uji Koneksi & Kebocoran Transaksi (idle in transaction)
go run ./tools/loadtest -mode check
```

### Pengujian pada `api-students`
```bash
cd api-students

# 1. Uji Rebutan Kuota Pembimbing: 30 mahasiswa mendaftar ke dosen kuota 3
go run ./tools/loadtest -mode assign

# 2. Uji Satu Mahasiswa ke Banyak Pembimbing Sekaligus (Integrity Check)
go run ./tools/loadtest -mode double

# 3. Uji Tukar Pembimbing Berlawanan Arah (Deadlock Check)
go run ./tools/loadtest -mode switch

# 4. Uji Kesehatan & Bebas Transaksi Gantung
go run ./tools/loadtest -mode check
```

---

## Verifikasi Kualitas Kode (`go vet` & `go test`)

```powershell
# Di root masing-masing subproyek:
go vet ./... ; go test ./...
```

| Subproyek | Hasil `go vet` | Hasil `go test` | Keterangan |
|---|---|---|---|
| `latihan-fiber` | **Bersih (Clean)** | `ok latihan-fiber/app/service` | Lulus seluruh pengujian unit rule SKS |
| `api-students` | **Bersih (Clean)** | `ok api-students/app/service` | Lulus seluruh pengujian unit rule student & auth |

---

## Kesimpulan

Penerapan **Database Transactions** dan **Concurrency Control** pada Modul 9 melengkapi fondasi sistem backend kelas produksi:

1. **Integritas Multi-Tabel Terjamin:** Transaksi membungkus mutasi banyak tabel ke dalam satu unit yang atomik; kegagalan pada langkah mana pun di-*rollback* secara utuh tanpa meninggalkan *data sampah*.
2. **Bebas Anomali Konkurensi:** Melalui kombinasi **Atomic UPDATE** (perebutan kuota), **Pessimistic Locking** (akumulasi kuota/SKS per entitas), dan **Optimistic Locking** (konflik pembaruan versi admin), sistem terbukti kebal dari anomali *over-enrollment* dan *lost update*.
3. **Bebas Deadlock:** Pengurutan kunci sumber daya secara teratur (*consistent ordering*) menghilangkan siklus saling tunggu antar-transaksi serentak.
4. **Pertahanan Berlapis (*Defense in Depth*):** Selain logika aplikasi yang ketat, database dilengkapi batasan bawaan (`CHECK` & `UNIQUE`) sebagai benteng pengaman terakhir (*circuit breaker*).

