# Go From Zero

Repository latihan dan tugas mata kuliah pemrograman backend menggunakan bahasa Go, disusun bertahap per modul mulai dari dasar sintaks Go hingga penerapan Clean Architecture, authentication, dan authorization dengan PostgreSQL.

## Identitas

- **Nama:** Zelvia Rani Febrianti Dwi Saputri
- **NIM:** 434241018
- **Kelas:** TI-C1/B2
- **Program Studi:** D4 Teknik Informatika, Fakultas Vokasi, Universitas Airlangga

## Struktur Repository

```text
go-from-zero/
├── modul1/           # Dasar sintaks Go & pengenalan Fiber
├── modul2/           # REST API dasar dengan Fiber (in-memory)
├── modul3/           # Migrasi ke PostgreSQL + repository pattern
├── modul4/           # Restrukturisasi ke Clean Architecture
├── modul5/           # Authentication (JWT, bcrypt, refresh token)
├── modul6/           # Authorization & Role Based Access Control (RBAC)
│   ├── latihan-fiber/
│   └── api-students/
└── .gitignore
```

## Ringkasan Progres per Modul

| Modul | Fokus | Deskripsi Singkat |
|-------|-------|--------------------|
| Modul 1 | Dasar Go & Fiber | Pengenalan sintaks Go, setup awal project Fiber |
| Modul 2 | REST API dasar | CRUD lengkap (list/get/create/replace/patch/delete) dengan data in-memory, response envelope terstandarisasi |
| Modul 3 | Integrasi Database | Migrasi ke PostgreSQL, penerapan repository pattern, health check koneksi database |
| Modul 4 | Clean Architecture | Pemisahan layer (handler, service, repository), business rules murni + unit test, middleware & route dalam package terpisah, graceful shutdown |
| Modul 5 | Authentication | Register, login, access token (JWT) + refresh token, bcrypt, rate limiter login, penutupan kerentanan umum (algorithm confusion, user enumeration, mass assignment, dll) |
| Modul 6 | Authorization (RBAC) | Skema roles/permissions di database, `PermissionSet` fail-closed, middleware `RequirePermission`, pemeriksaan kepemilikan di service, dua status akses 401 vs 403 |

## Teknologi yang Digunakan

- **Bahasa:** Go
- **Framework:** [Fiber](https://gofiber.io/)
- **Database:** PostgreSQL
- **Autentikasi:** JWT (HS256) + bcrypt
- **Pengujian API:** Postman

## Cara Menjalankan

Masuk ke folder modul dan project yang diinginkan, misal modul6/api-students:

```bash
cd modul6/api-students
cp .env.example .env   # sesuaikan konfigurasi database & JWT_SECRET
go mod tidy
go run .
```

Beberapa modul (mis. Modul 6) berisi lebih dari satu project di dalamnya (`latihan-fiber` dan `api-students`) — masing-masing punya `.env`, port, dan database sendiri, lihat README di dalam folder modul terkait untuk detailnya.

## Catatan

Setiap modul merupakan iterasi dari modul sebelumnya (`modul(n) = modul(n-1)` + perbaikan/penambahan fitur), sehingga histori commit di setiap modul dapat ditelusuri secara bertahap sesuai proses pengerjaan. File source yang tidak berubah dari modul sebelumnya tetap disalin-maju (*copy-forward*) ke folder modul terbaru agar tiap modul dapat dijalankan berdiri sendiri; commit untuk berkas semacam ini ditandai dengan prefix `chore(...)` (bukan `feat(...)`) pada pesan commit untuk membedakannya dari perubahan sungguhan pada modul tersebut.