# api-students

REST API sederhana untuk data mahasiswa. REST API & HTTP Deep Dive

Data masih disimpan di memori (slice Go). Setiap server dimatikan,
seluruh data hilang. Persistensi baru masuk pada pertemuan 3.

## Menjalankan

```bash
go mod tidy
go run .
# server berjalan di http://localhost:3001
```

## Struktur Berkas

```
api-students/
├── go.mod
├── go.sum
├── main.go      # konfigurasi aplikasi, middleware, dan route
├── model.go     # struct entitas, request, dan respons
├── helper.go    # amplop respons dan pembacaan query string
├── handler.go   # fungsi penangan tiap endpoint
└── README.md    # dokumen ini
```

## Bentuk Respons Baku

```jsonc
// Berhasil
{ "success": true, "message": "...", "data": { ... } }

// Berhasil, berupa daftar
{ "success": true, "message": "...", "data": [ ... ], "meta": { ... } }

// Gagal biasa
{ "success": false, "message": "mahasiswa tidak ditemukan" }

// Gagal validasi
{ "success": false, "message": "validasi gagal",
  "errors": { "grade": "harus di antara 0 dan 4" } }
```

## Kontrak API

| Metode | Endpoint | Parameter | Contoh Body Permintaan | Status Mungkin | Contoh Respons |
|---|---|---|---|---|---|
| GET | `/api/v1/students` | Query: `page` (default 1), `limit` (default 10, maks 50), `search` (nama, tidak case-sensitive), `sort` (`id`\|`nim`\|`name`\|`grade`\|`created_at`), `order` (`asc`\|`desc`), `is_active` (`true`\|`false`), `min_grade`, `max_grade` | — | 200 | `{"success":true,"message":"daftar mahasiswa berhasil diambil","data":[{"id":1,"nim":"434241018","name":"Zelvia Rani","grade":3.8,"is_active":true,"created_at":"2026-08-29T00:12:08Z"}],"meta":{"page":1,"limit":10,"total":1,"total_pages":1}}` |
| GET | `/api/v1/students/:id` | Path: `id` (int) | — | 200, 400 (id bukan angka), 404 | `{"success":true,"message":"mahasiswa ditemukan","data":{"id":1,"nim":"434241018","name":"Zelvia Rani","grade":3.8,"is_active":true,"created_at":"..."}}` |
| POST | `/api/v1/students` | Header: `Content-Type: application/json` wajib | `{"nim":"434241018","name":"Zelvia Rani","grade":3.8}` | 201 (header `Location`), 400, 409 (NIM ganda), 415, 422 | `{"success":true,"message":"mahasiswa berhasil dibuat","data":{"id":1,"nim":"434241018","name":"Zelvia Rani","grade":3.8,"is_active":true,"created_at":"..."}}` |
| PUT | `/api/v1/students/:id` | Path: `id`. Seluruh field wajib dikirim (kecuali NIM, tidak bisa diganti) | `{"name":"Zelvia Rani Febrianti","grade":4.0,"is_active":true}` | 200, 400, 404, 415, 422 | `{"success":true,"message":"mahasiswa berhasil diganti seluruhnya","data":{"id":1,"nim":"434241018","name":"Zelvia Rani Febrianti","grade":4,"is_active":true,"created_at":"..."}}` |
| PATCH | `/api/v1/students/:id` | Path: `id`. Hanya kirim field yang ingin diubah | `{"grade":3.99}` | 200, 400 (tidak ada field diubah), 404, 415, 422 | `{"success":true,"message":"mahasiswa berhasil diperbarui sebagian","data":{"id":1,"nim":"434241018","name":"Zelvia Rani Febrianti","grade":3.99,"is_active":true,"created_at":"..."}}` |
| DELETE | `/api/v1/students/:id` | Path: `id` | — | 204 (tanpa body), 400, 404 | *(tidak ada body)* |

## Catatan Desain

- **NIM tidak bisa diubah lewat PUT/PATCH.** NIM adalah identitas
  permanen mahasiswa (mirip primary key alami), sehingga sengaja
  dikeluarkan dari `ReplaceStudentRequest` dan `PatchStudentRequest`.
  Bila NIM perlu dikoreksi karena salah input, itu kasus administratif
  khusus yang di luar cakupan endpoint update biasa.
- **Batas atas `limit` dipatok 50**, lebih ketat daripada contoh 100
  pada materi pertemuan ini. Skala data mahasiswa per kelas/angkatan
  jauh lebih kecil daripada tabel pengguna umum, jadi batas atas yang
  wajar juga lebih kecil — tetap ada supaya `?limit=999999` tidak bisa
  menghabiskan memori server.
- **Duplikasi NIM dibalas 409 Conflict**, bukan 422. Bentuk datanya
  sudah benar dan lolos validasi field; masalahnya adalah bertentangan
  dengan data yang sudah ada — sesuai definisi 409 pada modul.
- **`grade` divalidasi pada rentang 0–4** (skala IPK), diterapkan
  konsisten di POST, PUT, dan PATCH.
