# Modul 10 — API dengan MongoDB

> **Praktikum Pemrograman Backend Lanjut** | D4 Teknik Informatika – Fakultas Vokasi, Universitas Airlangga  
> Pertemuan 10 | Poliglot Persistence (PostgreSQL & MongoDB), Document Model, Embedding vs Referencing, Atomic Update, dan Aggregation Pipeline

---

Modul 10 memperluas arsitektur REST API yang telah dibangun pada modul-modul sebelumnya (Clean Architecture, Fiber, JWT, RBAC, dan Database Transactions). Fokus utama modul ini adalah menerapkan arsitektur **poliglot persistence (*polyglot persistence*)**, yaitu menjalankan dua jenis database berbeda secara berdampingan dalam satu aplikasi backend.

Prinsip fundamental pada pertemuan ini: **MongoDB tidak menggantikan PostgreSQL**. Data inti relasional (pengguna, kelas kuliah, kartu rencana studi, mahasiswa, dan izin hak akses RBAC) tetap dikelola di PostgreSQL karena membutuhkan jaminan ACID, relasi tabel ketat, dan integritas multi-baris. MongoDB digunakan untuk menyimpan data yang berstruktur fleksibel, hierarkis/bersarang (*nested*), dan sarat operasi analitik:
- **`latihan-fiber`**: Fitur ulasan dan penilaian mata kuliah (`course_reviews`) beserta tanggapan bertingkat (*nested replies*) dan rekapitulasi rating.
- **`api-students`**: Fitur portofolio mahasiswa (`student_portfolios`) yang memuat data proyek bersarang, sertifikasi keahlian, dan statistik agregasi teknologi.

---

## Tujuan Pembelajaran

Setelah menyelesaikan modul ini, mahasiswa diharapkan mampu:

1. **Memahami Konsep Poliglot Persistence:** Menjalankan PostgreSQL dan MongoDB secara berdampingan dalam satu aplikasi Go/Fiber serta mengelola koneksi dan *health check* kedua database.
2. **Memahami Document Model & BSON:** Menjelaskan perbedaan model dokumen (*collection*, *document*, *field*, *BSON*, dan *ObjectID*) dengan model relasional tabel (*table*, *row*, *column*).
3. **Menerapkan Desain Skema (Embedding vs Referencing):** Mengambil keputusan arsitektural kapan data anak disimpan bersarang di dalam dokumen induk (*embedding*) dan kapan cukup dirujuk via ID (*referencing*), dengan mempertimbangkan batas ukuran fisik dokumen 16 MB.
4. **Integrasi Driver Resmi MongoDB v2:** Menghubungkan aplikasi Go ke MongoDB memakai `go.mongodb.org/mongo-driver/v2` tanpa merusak prinsip pemisahan *Repository Pattern* dan *Clean Architecture*.
5. **Operasi Pembaruan Atomik Dokumen:** Memanfaatkan operator pembaruan atomik (`$set`, `$inc`, `$push`, `$addToSet`, `$pull`) dan menyusun kueri bersyarat untuk mencegah *race condition* penambahan data melebihi kuota.
6. **Menerapkan Indeks Database NoSQL:** Merancang *unique compound index* untuk mencegah duplikasi data serta *multikey index* untuk mengoptimalkan pencarian data di dalam array.
7. **Membangun Aggregation Pipeline:** Menggunakan tahapan operator analitik (`$match`, `$group`, `$unwind`, `$facet`, `$sort`, `$limit`) untuk menghasilkan rekapitulasi statistik rating dan teknologi terpopuler.
8. **Mencegah NoSQL Injection:** Menerapkan pengikatan data ketat (*strict struct decoding*) pada lapisan request handler guna mencegah injeksi operator MongoDB melalui payload JSON.

---

## Struktur Proyek

```text
modul10/
├── README.md               # Dokumentasi panduan Modul 10 (berkas ini)
├── latihan-fiber/          # Subproyek 1: Ulasan Mata Kuliah (Materi Terbimbing)
│   ├── app/
│   │   ├── model/          # Model entitas (review.go, course.go, user.go, auth.go)
│   │   ├── repository/     # ReviewRepository (MongoDB) & CourseRepository (PostgreSQL)
│   │   └── service/        # ReviewService, aturan bisnis review_rules.go & unit test
│   ├── config/             # Environment loader & logger
│   ├── database/           # Koneksi postgres.go & mongo.go (driver v2)
│   ├── migrations/         # DDL skema PostgreSQL 001-007 (termasuk permission moderasi)
│   ├── tools/loadtest/     # Tool pengujian konkurensi (load testing)
│   └── main.go             # Inisialisasi pool PostgreSQL & client MongoDB
└── api-students/           # Subproyek 2: Portofolio Mahasiswa (Tugas Mandiri C)
    ├── app/
    │   ├── model/          # Model entitas (portfolio.go, student.go, supervisor.go)
    │   ├── repository/     # PortfolioRepository (MongoDB) & Student/Supervisor (Postgres)
    │   └── service/        # PortfolioService, aturan bisnis portfolio_rules.go & unit test
    ├── config/             # Environment loader & logger
    ├── database/           # Koneksi postgres.go & mongo.go (driver v2)
    ├── migrations/         # DDL skema PostgreSQL 001-006 & seeder
    ├── tools/loadtest/     # Tool pengujian beban penambahan proyek serentak
    └── main.go             # Inisialisasi pool PostgreSQL & client MongoDB
```

### Perbandingan Subproyek

| Atribut | `latihan-fiber` | `api-students` |
|---|---|---|
| **Port Default** | `3000` | `3001` |
| **Database Relasional** | PostgreSQL (`praktikum_backend`) | PostgreSQL (`db_api_students`) |
| **Database NoSQL** | MongoDB (`praktikum_backend`) | MongoDB (`db_api_students`) |
| **Koleksi MongoDB** | `course_reviews` | `student_portfolios` |
| **Domain Kasus** | Ulasan & Rating Mata Kuliah | Portofolio Prestasi & Proyek Mahasiswa |
| **Relasi Embedded** | Balasan ulasan (`replies`) & array voter (`helpful_by`) | Proyek mandiri (`projects`) & sertifikat (`certificates`) |
| **Pencegahan Race Condition** | Pola `replies.49` (maksimal 50 balasan per ulasan) | Pola `projects.19` (maksimal 20 proyek per portofolio) |
| **Agregasi Analitik** | `$facet`: rekap rating, distribusi bintang, & top tags | `$unwind` + `$group`: 10 teknologi paling banyak digunakan |

---

## Pemetaan Tujuan Pembelajaran ke Implementasi

| # | Konsep / Materi | Implementasi di `latihan-fiber` | Implementasi di `api-students` |
|---|---|---|---|
| 1 | Poliglot Persistence & Dual Health Check | `database/mongo.go` & `route/route.go` (`GET /health` periksa PostgreSQL + MongoDB) | `database/mongo.go` & `route/route.go` (`GET /health` periksa PostgreSQL + MongoDB) |
| 2 | Clean Model Isolation | `app/model/review.go` murni tanpa tipe BSON (`ID string`) | `app/model/portfolio.go` murni tanpa tipe BSON (`ID string`) |
| 3 | Embedding Data Bersarang | `app/repository/review_repository.go` (array `replies` di dalam dokumen ulasan) | `app/repository/portfolio_repository.go` (array `projects` & `certificates`) |
| 4 | Referencing Lintas DB | `course_id` & `user_id` merujuk data tabel PostgreSQL | `student_id` merujuk ID mahasiswa di PostgreSQL |
| 5 | Indeksasi Unik & Multikey | `EnsureIndexes`: unik `(course_id, user_id)` & multikey pada `tags` | `EnsureIndexes`: unik `student_id` & multikey pada `projects.technologies` |
| 6 | Atomic Conditional Update | `$push` bersyarat `replies.49: {$exists: false}` & `$addToSet` + `$inc` pada `MarkHelpful` | `$push` bersyarat `projects.19: {$exists: false}` & `$pull` pada penghapusan proyek |
| 7 | Aggregation Pipeline | `Summary`: `$match` -> `$facet` (`$group`, distribution, `$unwind` top tags) | `GetTechStats`: `$unwind` `projects` -> `$unwind` `technologies` -> `$group` -> `$sort` -> `$limit 10` |
| 8 | Pencegahan NoSQL Injection | Binding request via struct bertipe tetap (`CreateReviewRequest`) | Binding request via struct bertipe tetap (`ProjectRequest`) |

---

## Landasan Arsitektur & Konsep Kunci

### 1. Poliglot Persistence & Batasan Antar-Database
Menggabungkan dua sistem basis data menuntut pemahaman atas batasan-batasan teknis berikut:
- **Tidak ada FOREIGN KEY Lintas Database:** MongoDB tidak dapat memverifikasi keberadaan data induk di PostgreSQL secara otomatis. Lapisan *Service* bertindak sebagai gerbang validasi tunggal yang memverifikasi eksistensi relasi ke PostgreSQL sebelum menulis ke MongoDB.
- **Tidak ada Transaksi Lintas Database:** Operasi penulisan ke PostgreSQL dan MongoDB berjalan di dua sistem terpisah. Operasi dirancang idempoten atau mengizinkan *eventual consistency* untuk domain ulasan/portofolio.
- **Pemeriksaan Kesehatan Ganda (*Dual Health Check*):** Endpoint `GET /health` memverifikasi koneksi PostgreSQL pool dan MongoDB client ping. Kegagalan salah satu database menghasilkan respons `503 Service Unavailable` dengan pesan diagnostik yang spesifik.

### 2. Strategi Embedding vs. Referencing
- **Embedding (Disarangkan):** Dipilih untuk data yang siklus hidupnya bergantung penuh pada dokumen induk dan selalu dibaca bersamaan (contoh: balasan ulasan pada `course_reviews` serta entri proyek pada `student_portfolios`).
- **Referencing (Dirujuk):** Dipilih saat entitas memiliki domain terpisah di PostgreSQL (`course_id`, `student_id`) atau jumlahnya berpotensi tumbuh tanpa batas guna menghindari batas ukuran dokumen fisik BSON (16 MB).

### 3. Pembaruan Atomik Dokumen & Pola Filter Bersyarat
Untuk menjamin batas maksimal elemen array tanpa mengalami *race condition* di bawah konkurensi tinggi, pemeriksaan kuota diletakkan langsung di dalam kriteria filter kueri MongoDB (*check-and-act in single atomic operation*):
- **Batas 50 Balasan (`latihan-fiber`):**
  ```go
  bson.M{
      "_id": oid,
      "replies.49": bson.M{"$exists": false}, // Elemen ke-50 belum terisi
  }
  ```
- **Batas 20 Proyek Portofolio (`api-students`):**
  ```go
  bson.M{
      "student_id": studentID,
      "projects.19": bson.M{"$exists": false}, // Elemen ke-20 belum terisi
  }
  ```
Jika kapasitas array telah penuh, MongoDB mengembalikan `ErrNoDocuments` (0 dokumen terpengaruh), yang kemudian diterjemahkan oleh repositori menjadi kode error domain `409 Conflict`.

### 4. Aggregation Pipeline
Aggregation pipeline mengolah data secara berantai menyerupai pipa pemrosesan:
- Pada `latihan-fiber`, tahapan `$facet` digunakan untuk mengeksekusi tiga sub-agregasi independen secara paralel dalam satu kali perjalanan kueri: statistik rating rata-rata, sebaran bintang (1-5), dan lima tag ulasan paling populer.
- Pada `api-students`, tahapan `$unwind` bertingkat digunakan untuk meratakan array proyek dan array teknologi sebelum dikelompokkan dengan `$group` dan diurutkan secara menurun (`$sort`) untuk menghasilkan 10 keahlian teknologi teratas.

---

## Alur Integrasi Lintas Database (Mermaid)

```mermaid
sequenceDiagram
    autonumber
    actor Mhs as Mahasiswa (Klien)
    participant Svc as ReviewService
    participant PG as PostgreSQL (CourseRepo)
    participant MG as MongoDB (ReviewRepo)

    Mhs->>Svc: POST /api/v1/courses/:id/reviews
    Note over Svc: 1. Validasi Autentikasi & Deklaratif Struct

    rect rgb(235, 245, 255)
        Note over Svc, PG: 2. Validasi Relasional di PostgreSQL
        Svc->>PG: FindByID(courseID)
        alt Kelas Tidak Ditemukan
            PG-->>Svc: ErrNotFound
            Svc-->>Mhs: 404 Not Found (COURSE_NOT_FOUND)
        else Kelas Ditemukan
            PG-->>Svc: Course Entity
        end

        Svc->>PG: IsEnrolled(courseID, userID)
        alt Mahasiswa Tidak Terdaftar
            PG-->>Svc: false
            Svc-->>Mhs: 403 Forbidden (NOT_ENROLLED)
        else Terdaftar Aktif
            PG-->>Svc: true
        end
    end

    rect rgb(235, 255, 245)
        Note over Svc, MG: 3. Eksekusi Dokumen di MongoDB
        Svc->>MG: Create(reviewDocument)
        alt Sudah Pernah Menulis Ulasan (Unique Key Violation)
            MG-->>Svc: E11000 Duplicate Key Error
            Svc-->>Mhs: 409 Conflict (ALREADY_REVIEWED)
        else Berhasil Disimpan
            MG-->>Svc: Inserted Review (BSON ObjectId -> String ID)
            Svc-->>Mhs: 201 Created (Data Review & Location Header)
        end
    end
```

---

## Daftar Endpoint REST API

Seluruh endpoint menggunakan awalan `/api/v1`.

### 1. Subproyek `latihan-fiber` (Port 3000)

| Method | Endpoint | Hak Akses | Deskripsi & Operasi Basis Data |
|---|---|---|---|
| `GET` | `/health` | Publik | Health check ketersediaan server, koneksi PostgreSQL, dan MongoDB |
| `POST` | `/auth/login` | Publik | Autentikasi pengguna & penerbitan token JWT |
| `GET` | `/courses/:id/reviews` | Login (JWT) | Mengambil daftar ulasan per kelas (Cursor pagination BSON ID & filter tag) |
| `GET` | `/courses/:id/reviews/summary` | Login (JWT) | Rekapitulasi ulasan: rata-rata bintang, sebaran rating, dan top tags via `$facet` |
| `POST` | `/courses/:id/reviews` | Login (Mahasiswa) | Menulis ulasan (Verifikasi status pendaftaran kelas di PostgreSQL; simpan ke MongoDB) |
| `GET` | `/reviews/:id` | Login (JWT) | Mengambil satu dokumen detail ulasan berdasarkan ObjectID |
| `PATCH` | `/reviews/:id` | Login (Pemilik) | Pembaruan parsial ulasan pribadi (`rating`, `comment`, `tags`) secara atomik |
| `DELETE` | `/reviews/:id` | Pemilik / `review:moderate` | Menghapus ulasan (dapat dilakukan oleh pemilik atau role admin) |
| `POST` | `/reviews/:id/replies` | Login (JWT) | Menambah tanggapan ulasan secara embedded (maksimal 50 balasan via pola `replies.49`) |
| `POST` | `/reviews/:id/helpful` | Login (JWT) | Menandai ulasan bermanfaat (Atomik `$addToSet` voter & `$inc` helpful counter) |

### 2. Subproyek `api-students` (Port 3001)

| Method | Endpoint | Hak Akses | Deskripsi & Operasi Basis Data |
|---|---|---|---|
| `GET` | `/health` | Publik | Health check ketersediaan server, PostgreSQL, dan MongoDB |
| `POST` | `/auth/login` | Publik | Autentikasi pengguna & perolehan token JWT |
| `GET` | `/students/:id/portfolio` | Pemilik / `student:read:any` | Mengambil dokumen profil portofolio, proyek, dan sertifikasi |
| `PUT` | `/students/:id/portfolio` | Pemilik / `student:update:any` | Membuat atau memperbarui dokumen portofolio secara menyeluruh (*upsert*) |
| `POST` | `/students/:id/portfolio/projects` | Pemilik / `student:update:any` | Menambah item proyek ke portofolio (Atomik bersyarat maksimal 20 proyek) |
| `DELETE` | `/students/:id/portfolio/projects/:projectId` | Pemilik / `student:update:any` | Menghapus proyek dari array portofolio menggunakan operator `$pull` |
| `GET` | `/portfolios/stats/technologies` | Login (JWT) | Statistik analitik 10 teknologi paling populer dari seluruh portofolio mahasiswa |

---

## Panduan Menjalankan & Verifikasi

### 1. Persiapan Lingkungan
1. Pastikan layanan MongoDB telah aktif di mesin lokal:
   ```powershell
   mongosh --eval "db.version()"
   ```
2. Pastikan basis data relasional PostgreSQL telah aktif dan migrasi hak akses moderasi telah dijalankan pada `latihan-fiber`:
   ```powershell
   psql -U postgres -d praktikum_backend -f migrations/007_review_permissions.sql
   ```
3. Salin berkas konfigurasi lingkungan pada masing-masing subproyek:
   - `latihan-fiber/.env.example` -> `latihan-fiber/.env`
   - `api-students/.env.example` -> `api-students/.env`

### 2. Menjalankan Layanan
Jalankan masing-masing server pada terminal terpisah:
```powershell
# Menjalankan Subproyek 1 (Port 3000)
cd modul10/latihan-fiber
go run main.go

# Menjalankan Subproyek 2 (Port 3001)
cd modul10/api-students
go run main.go
```

### 3. Pengujian Konkurensi & Integritas Dokumen
Untuk membuktikan ketahanan pembatasan kuota proyek secara atomik saat menerima request serentak:
```powershell
cd modul10/api-students
go run ./tools/loadtest -mode projects
```
Skenario pengujian mengisi 18 proyek awal, kemudian menembakkan 10 request penambahan proyek secara bersamaan. Pengendalian kueri atomik menjamin tepat 2 request yang berhasil (`201 Created`) hingga mencapai batas maksimal 20, dan 8 request lainnya ditolak dengan kode `409 Conflict (PROJECT_LIMIT)`.
