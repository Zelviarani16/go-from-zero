# Go From Zero

Repository latihan dan tugas mata kuliah pemrograman backend menggunakan bahasa Go, disusun bertahap per modul mulai dari dasar sintaks Go hingga penerapan Clean Architecture dengan PostgreSQL.

## Identitas

- **Nama:** Zelvia Rani Febrianti Dwi Saputri
- **NIM:** 434241018
- **Kelas:** TI-C1/B2
- **Program Studi:** D4 Teknik Informatika, Fakultas Vokasi, Universitas Airlangga

## Struktur Repository

```
go-from-zero/
├── modul1/           # Dasar sintaks Go & pengenalan Fiber
├── modul2/           # REST API dasar dengan Fiber (in-memory)
├── modul3/           # Migrasi ke PostgreSQL + repository pattern
├── modul4/           # Restrukturisasi ke Clean Architecture
└── .gitignore
```

## Ringkasan Progres per Modul

| Modul | Fokus | Deskripsi Singkat |
|-------|-------|--------------------|
| Modul 1 | Dasar Go & Fiber | Pengenalan sintaks Go, setup awal project Fiber |
| Modul 2 | REST API dasar | CRUD lengkap (list/get/create/replace/patch/delete) dengan data in-memory, response envelope terstandarisasi |
| Modul 3 | Integrasi Database | Migrasi ke PostgreSQL, penerapan repository pattern, health check koneksi database |
| Modul 4 | Clean Architecture | Pemisahan layer (handler, service, repository), business rules murni + unit test, middleware & route dalam package terpisah, graceful shutdown |

## Teknologi yang Digunakan

- **Bahasa:** Go
- **Framework:** [Fiber](https://gofiber.io/)
- **Database:** PostgreSQL
- **Pengujian API:** Postman

## Cara Menjalankan

Masuk ke folder modul dan project yang diinginkan, misal modul4/api-students:

```bash
cd modul4/api-students
cp .env.example .env   # sesuaikan konfigurasi database
go mod tidy
go run main.go
```

## Catatan

Setiap modul merupakan iterasi dari modul sebelumnya (`modul(n) = modul(n-1)` + perbaikan/penambahan fitur), sehingga histori commit di setiap modul dapat ditelusuri secara bertahap sesuai proses pengerjaan.