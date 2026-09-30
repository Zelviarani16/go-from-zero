# Modul 7 — Advanced API Design

> **Praktikum Pemrograman Backend Lanjut** | D4 Teknik Informatika – Fakultas Vokasi, Universitas Airlangga
> Pertemuan 7 | 100 menit terbimbing + 100 menit tugas mandiri

Pertemuan 7 melanjutkan `latihan-fiber` dan `api-students` dari Modul 6.
Fokus utama adalah **memperhalus dan menguatkan kualitas API** yang sudah ada —
bukan menambah lapisan arsitektur baru, melainkan memperbaiki perilaku yang
tidak terlihat saat API "jalan" tetapi bermasalah saat skala membesar.

---

## Tujuan Pembelajaran

Setelah menyelesaikan pertemuan ini, mahasiswa diharapkan mampu:

1. Mengganti validasi imperatif dengan **validasi deklaratif** memakai
   `go-playground/validator`, termasuk membuat aturan validasi sendiri
   (custom rule seperti *strongpassword*).
2. Menjelaskan perbedaan perilaku tag **`omitempty`** dan **`omitnil`**, serta
   memilih yang tepat untuk endpoint PATCH (partial update).
3. Menerapkan **pagination berbasis cursor** (keyset pagination) dan menjelaskan
   masalah nyata yang tidak dapat diselesaikan pagination berbasis offset
   (data bergeser/duplikat saat ada insert di tengah sesi).
4. Melayani lebih dari satu format respons melalui **content negotiation**,
   serta membedakan header `Accept` dari `Content-Type`.
5. Memusatkan seluruh pembentukan respons kegagalan pada satu **ErrorHandler**,
   sehingga bentuknya seragam dan detail teknis tidak bocor ke klien.
6. Menjelaskan mengapa **kode error yang stabil** dan **`request_id`** membuat
   sebuah API jauh lebih mudah dirawat dan di-debug.
7. Menemukan, mendiagnosis, dan memperbaiki kesalahan pada kode yang tidak
   ditulis sendiri — baik yang ditolak compiler maupun yang lolos compiler
   tetapi salah perilaku (*behavior bug*).

---

## Struktur

```text
modul7/
├── latihan-fiber/      # Materi terbimbing — domain users, endpoint /users
└── api-students/       # Tugas Mandiri — domain students, endpoint /students
```

| | latihan-fiber | api-students |
|---|---|---|
| Port | 3000 | 3001 |
| Database | `praktikum_backend` | `db_api_students` |
| Fokus Modul 7 | Perbaikan E1–E9 (fitur baru) | Konfirmasi kualitas (`go vet` & `go test`) |

---

## Pemetaan Tujuan Pembelajaran ke Implementasi

| # | Tujuan | Implementasi di `latihan-fiber` |
|---|---|---|
| 1 | Validasi deklaratif + custom rule | `helper/validator.go` — rule `strongpassword` (min 1 angka, tolak password umum) |
| 2 | `omitnil` untuk PATCH | `app/model/user.go` — field pointer (`*string`, `*bool`); body `{}` → 400 |
| 3 | Cursor Pagination | `app/repository/user_repository.go` — kursor `(created_at, id)` di-encode Base64 |
| 4 | Content Negotiation | Handler `GET /users` — `Accept: text/csv` → CSV; `Accept: application/xml` → 406 |
| 5 | Terpusat di ErrorHandler | `middleware/error_handler.go` — satu titik; pesan DB disamarkan (*fail closed*) |
| 6 | Kode error stabil + request_id | Semua respons error membawa `code` (string konstan) dan `request_id` (UUID) |
| 7 | Debug kode orang lain | Perbaikan bug E1–E9 pada kode yang sudah ada di repo |

---

## Cursor Pagination — Cara Kerja (Tujuan #3)

Kursor berbentuk string `<unix_nano>|<id>` yang di-encode ke Base64 URL-safe,
sehingga aman dikirim sebagai query parameter tanpa karakter khusus.

```
GET /api/v1/users?limit=5
→ { "data": [...], "meta": { "has_more": true, "next_cursor": "MTY5..." } }

GET /api/v1/users?limit=5&cursor=MTY5...
→ halaman berikutnya, dimulai tepat setelah baris terakhir halaman sebelumnya
```

**Keunggulan vs OFFSET:**
- Tidak ada duplikasi/data terlewat saat ada INSERT di tengah sesi paginasi.
- Performa stabil di dataset besar (tidak perlu scan semua baris awal).
- Kursor hanyalah Base64 biasa — bisa di-*decode* dan dibaca manusia (`echo "..." | base64 -d`).

---

## Menjalankan

### latihan-fiber
```bash
cd latihan-fiber
cp .env.example .env   # isi DB_PASSWORD dan JWT_SECRET
go run .
```

### api-students
```bash
cd api-students
cp .env.example .env   # isi DB_PASSWORD dan JWT_SECRET
go run .
```

---

## Hasil `go vet` & `go test`

```powershell
# Di dalam masing-masing folder:
go vet ./... ; go test ./...
```

| Project | `go vet` | `go test` |
|---|---|---|
| `latihan-fiber` | Bersih, tanpa warning | `[no test files]` — fokus modul di implementasi fitur |
| `api-students` | Bersih, tanpa warning | `ok api-students/app/service` — unit test service layer lulus |

---

## Pengujian

Seluruh skenario pengujian Modul 7 menggunakan Postman Collection.

Digunakan bersama environment **`go-from-zero-local`** yang sudah memiliki
variabel `base_fiber` dan `base_students`. Token login disimpan otomatis
oleh script di folder **"00 - Login Admin"**.

---

## Kesimpulan

Modul 7 membuktikan bahwa API yang sudah memiliki *Authentication* dan
*Authorization* (Modul 5–6) belum cukup jika tidak dirancang dengan baik
dari sisi kualitas dan ketahanan sistem:

- **Validasi deklaratif** membuat aturan bisnis lebih mudah dibaca dan diperluas.
- **`omitnil`** memastikan PATCH hanya mengubah field yang benar-benar dikirim.
- **Cursor Pagination** menggantikan OFFSET yang rapuh di dataset besar.
- **Content Negotiation** membuat API lebih fleksibel untuk berbagai klien.
- **ErrorHandler terpusat** menjaga keseragaman respons dan keamanan informasi internal.
- **Kode error stabil + `request_id`** sangat mempermudah debugging di production.
