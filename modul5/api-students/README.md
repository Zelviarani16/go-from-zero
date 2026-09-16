# api-students (Pertemuan 5 — Authentication & Security)

Lanjutan dari `api-students` Pertemuan 4 (Clean Architecture). Pada
Pertemuan 5, seluruh endpoint `students` ditutup bagi pemakai yang belum
login. Untuk itu ditambahkan sistem **register, login, access token
(JWT), refresh token, dan logout**, beserta perlindungan terhadap
kerentanan umum pada authentication.

**Tidak ada perubahan pada struktur Clean Architecture Pertemuan 4.**
Perubahan Pertemuan 5 murni menambah satu domain baru (`auth` + `user`)
mengikuti pola yang sama dengan domain `students`.

---

## Struktur Berkas

```text
api-students/

├── app/
│   ├── model/
│   │   ├── student.go
│   │   ├── user.go
│   │   │   # entitas User (password TIDAK PERNAH ikut ter-serialize: json:"-")
│   │   └── auth.go                    BARU
│   │       # RegisterRequest, LoginRequest, RefreshRequest,
│   │       # TokenPair, RefreshToken (row DB), AuthUser (isi klaim token)
│   │
│   ├── repository/
│   │   ├── student_repository.go
│   │   ├── user_repository.go         BARU
│   │   │   # FindByID, FindByUsername (case-insensitive), Create
│   │   └── token_repository.go        BARU
│   │       # Save, FindActive, Revoke, RevokeAllForUser (refresh token)
│   │
│   └── service/
│       ├── student_rules.go / student_service.go
│       ├── auth_rules.go              BARU
│       │   # ValidateRegister, ValidateLogin, checkPasswordStrength — murni,
│       │   # tidak menyentuh Fiber maupun database
│       ├── auth_rules_test.go         BARU
│       └── auth_service.go            BARU
│           # Register, Login, Refresh, Logout, Me
│
├── config/
│   └── app.go
│       # + BodyLimit 1 MB, menerima AuthService & JWTManager
│
├── helper/
│   ├── response.go / request.go
│   ├── security.go                    BARU
│   │   # HashPassword & VerifyPassword (bcrypt), VerifyDummyPassword,
│   │   # RandomToken (crypto/rand), SHA256Hex (hash refresh token)
│   ├── jwt.go                         BARU
│   │   # JWTManager: GenerateAccess & Parse (JWT HS256)
│   └── context.go                     BARU
│       # CurrentUser(c) membaca identitas dari fiber.Locals
│
├── middleware/
│   ├── middleware.go
│   │   # corsPolicy diperketat: hanya origin dari ALLOWED_ORIGINS
│   └── auth.go                        BARU
│       # RequireAuth (memeriksa Bearer token) & LoginRateLimiter
│
├── migrations/
│   ├── 001_create_students.sql
│   └── 002_auth.sql                   BARU
│       # table users (+ role) dan refresh_tokens
│
├── route/route.go
│   # + group /auth (publik & semi-publik) dan /students kini terkunci
│
├── main.go
│   # + validasi JWT_SECRET (minimal 32 karakter) sebelum server menyala
│
├── .env / .env.example
│   # + JWT_SECRET, JWT_ISSUER, JWT_ACCESS_TTL_MINUTES,
│   #   JWT_REFRESH_TTL_DAYS, ALLOWED_ORIGINS
│
└── README.md
```

---

## Menyiapkan Basis Data dari Nol

### 1. Membuat database

```bash
psql -U postgres -c "CREATE DATABASE db_api_students;"
```

### 2. Menjalankan migration secara urut

```bash
psql -U postgres -d db_api_students -f migrations/001_create_students.sql
psql -U postgres -d db_api_students -f migrations/002_auth.sql
```

`002_auth.sql` membuat dua table baru:

- `users` — menyimpan akun pemakai. Column `password` **selalu berisi hash
  bcrypt**, tidak pernah plain text. Column `role` disiapkan sekarang,
  tetapi baru dipakai untuk membatasi akses pada Pertemuan 6.
- `refresh_tokens` — menyimpan **hash** dari refresh token (SHA-256),
  bukan token aslinya, dengan `ON DELETE CASCADE` ke `users` agar token
  ikut terhapus saat user-nya dihapus.

### 3. Membuat file `.env`

```bash
cp .env.example .env
```

Isi `DB_PASSWORD` sesuai PostgreSQL lokal, lalu buat `JWT_SECRET` acak:

```bash
openssl rand -hex 32
```

Tempel hasilnya ke `JWT_SECRET` pada `.env`. **Jangan mengarang sendiri
nilai secret ini.**

> Pada Windows PowerShell, bila `cp` tidak tersedia, salin `.env.example`
> menjadi `.env` secara manual. Sebagai pengganti `openssl`, PowerShell
> dapat memakai:
> `-join ((1..32) | ForEach-Object { '{0:x2}' -f (Get-Random -Max 256) })`

---

## Variabel Environment

| Variabel | Kegunaan | Contoh |
|---|---|---|
| `APP_PORT` | Port server Fiber | `3001` |
| `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_NAME` / `DB_SSLMODE` / `DB_MAX_CONNS` | Koneksi PostgreSQL | — |
| `DB_PASSWORD` | Kata sandi basis data | *(isi sendiri, jangan commit)* |
| `JWT_SECRET` | Kunci penanda tangan JWT, minimal 32 karakter acak | hasil `openssl rand -hex 32` |
| `JWT_ISSUER` | Nilai klaim `iss` pada token | `praktikum-backend` |
| `JWT_ACCESS_TTL_MINUTES` | Masa berlaku access token | `15` |
| `JWT_REFRESH_TTL_DAYS` | Masa berlaku refresh token | `7` |
| `ALLOWED_ORIGINS` | Origin yang boleh memanggil API (CORS) | `http://localhost:5173` |

> `.env` berisi kredensial lokal dan **tidak boleh di-commit**.
> `JWT_SECRET` asli tidak boleh muncul di manapun dalam laporan maupun
> repository — gunakan `.env.example` (nilainya dikosongkan) sebagai
> acuan.

Aplikasi **menolak menyala** bila `JWT_SECRET` kosong atau lebih pendek
dari 32 karakter (lihat `main.go`), agar tidak pernah berjalan dengan
secret yang mudah ditebak.

---

## Menjalankan Aplikasi

```bash
go mod tidy
go run .
```

Server berjalan pada `http://localhost:3001`.

---

## Menjalankan Unit Test

```bash
go test ./app/service/... -v
```

Test yang tersedia:

**Domain auth** (`app/service/auth_rules_test.go`):
- `TestCheckPasswordStrength` — tabel kasus password terlalu pendek, tanpa
  angka, tanpa huruf, password umum, dan password valid
- `TestValidateRegister` — kombinasi field kosong/invalid vs valid
- `TestValidateRegister_UsernameKarakterTidakValid` — username bersimbol
  ditolak
- `TestValidateLogin` — kelengkapan field login

**Domain students** (`app/service/student_rules_test.go`, dari
Pertemuan 4): `TestCountTotalPages`, `TestValidateCreate`,
`TestApplyPatch`.

Seluruh test murni menguji business rules (`auth_rules.go`,
`student_rules.go`) dan **tidak memerlukan** server Fiber maupun koneksi
PostgreSQL.

---

## Kontrak API

| Metode | Endpoint | Butuh Token? | Keterangan |
|---|---|---|---|
| GET | `/api/v1/health` | Tidak | Cek koneksi database |
| POST | `/api/v1/auth/register` | Tidak | 201, role selalu `"user"` |
| POST | `/api/v1/auth/login` | Tidak | Dibatasi rate limiter (5x/menit/IP). 200 → token pair, 401 gagal |
| POST | `/api/v1/auth/refresh` | Tidak (bawa `refresh_token`) | Rotasi token, 401 bila tidak aktif |
| POST | `/api/v1/auth/logout` | Tidak (bawa `refresh_token`) | Selalu 200 |
| GET | `/api/v1/auth/me` | **Ya** | Profil pemakai yang login |
| GET/POST/PUT/PATCH/DELETE | `/api/v1/students/**` | **Ya** | Sama seperti Pertemuan 4, kini di belakang `RequireAuth` |

Token dikirim lewat header:

```text
Authorization: Bearer <access_token>
```

---

## Alur Autentikasi

```text
REGISTER  → POST /auth/register {username, email, password}
            → password di-hash (bcrypt), role dipaksa "user" → 201

LOGIN     → POST /auth/login {username, password}
            → cocokkan hash → access token (JWT, 15 menit)
                             + refresh token (acak, 7 hari, disimpan sbg hash)

REQUEST   → GET /api/v1/students  Authorization: Bearer <access_token>
            → RequireAuth memeriksa signature & exp → identitas di Locals

EXPIRED   → 401 "access token kedaluwarsa"
            → POST /auth/refresh {refresh_token}
            → token lama dicabut (rotasi), pasangan baru diterbitkan

LOGOUT    → POST /auth/logout {refresh_token} → token dicabut
```

### Password: kenapa bcrypt, bukan SHA-256

SHA-256 dirancang cepat, sehingga cocok untuk brute force. bcrypt sengaja
lambat dan menyisipkan **salt acak** ke dalam hasilnya, sehingga dua user
dengan password sama tetap menghasilkan hash berbeda. Project ini memakai
**cost factor 12** (`helper/security.go`) — kompromi antara ketahanan
terhadap tebakan massal dan kecepatan login normal.

Password lama tidak pernah disimpan ulang sebagai plain text di log,
response, maupun tempat lain — field `Password` pada `model.User`
memakai tag `json:"-"` sehingga tidak pernah ikut ter-serialize.

### Access Token vs Refresh Token

| | Access Token | Refresh Token |
|---|---|---|
| Bentuk | JWT (HS256) yang ditandatangani | String acak 32 byte (`crypto/rand`) |
| Masa berlaku | 15 menit | 7 hari |
| Dipakai untuk | Setiap request ke endpoint terlindungi | Hanya untuk `/auth/refresh` |
| Disimpan di server? | Tidak | Ya, dalam bentuk **hash SHA-256** |
| Dapat dicabut seketika? | Tidak (tunggu kedaluwarsa) | Ya (`Revoke` / `RevokeAllForUser`) |

Setiap kali refresh token dipakai, ia langsung dicabut dan diganti yang
baru (**rotasi**) pada `AuthService.Refresh`. Dengan begitu satu refresh
token hanya berguna sekali; bila token yang sudah dicabut dipakai lagi,
itu tanda kuat token pernah dicuri.

---

## Middleware Perlindungan

| Middleware | Fungsi |
|---|---|
| `middleware.RequireAuth(jwt)` | Memeriksa header `Authorization: Bearer`, memvalidasi signature + `exp` + `iss`, menyimpan identitas ke `c.Locals`. Gagal → 401 + header `WWW-Authenticate: Bearer realm="api"`. Membedakan pesan **"kedaluwarsa"** vs **"tidak valid"** — perbedaan ini aman karena hanya memberi tahu client kapan harus memanggil `/auth/refresh`, bukan membocorkan identitas siapa pun. |
| `middleware.LoginRateLimiter()` | Maksimum 5 percobaan login per IP per menit. Percobaan ke-6 → 429 + header `Retry-After: 60`. |
| `corsPolicy` (di `middleware.go`) | Hanya origin dalam `ALLOWED_ORIGINS` yang diizinkan — sebelumnya `cors.New()` polos mengizinkan semua origin. |
| `BodyLimit: 1 MB` (di `config/app.go`) | Menolak request bertubuh terlalu besar. |

`helper.JWTManager.Parse` juga memeriksa secara eksplisit bahwa metode
tanda tangan token memang HMAC (`*jwt.SigningMethodHMAC`) sebelum
memverifikasi — mencegah *algorithm confusion* (token ber-`alg: none`
atau algoritma lain yang mencoba melewati pemeriksaan signature).

---

## Kerentanan yang Ditutup

| Kerentanan | Cara kerja serangan | Penutup pada kode ini |
|---|---|---|
| Algorithm confusion | Token dikirim dengan `alg: none` atau ditukar algoritmanya | `JWTManager.Parse` memeriksa method HMAC secara eksplisit |
| Secret lemah | Secret pendek/tertebak dipakai memalsukan token | `main.go` menolak menyala bila `JWT_SECRET` < 32 karakter |
| Brute force | Ribuan percobaan password/menit ke `/auth/login` | `LoginRateLimiter` — 5x/menit/IP, 429 + `Retry-After` |
| User enumeration | Pesan/waktu tanggap beda antara "user tak ada" vs "password salah" | Pesan sama persis + `VerifyDummyPassword` menyamakan waktu tanggap |
| Mass assignment | Client menyisipkan `"role":"admin"` saat register | `RegisterRequest` tidak memiliki field `role`; role dipaksa `"user"` di service |
| Password bocor lewat response | Field password ikut terkirim di JSON balasan | Tag `json:"-"` pada `model.User.Password` |
| Token tidak dapat dicabut | Token curian tetap sah sampai kedaluwarsa | Access token berumur pendek (15 menit); refresh token dapat dicabut & dirotasi |
| Payload terlalu besar | Request raksasa menghabiskan memori server | `BodyLimit: 1 MB` |
| CORS terlalu longgar | Semua origin bisa memanggil API bertoken | `ALLOWED_ORIGINS` via environment |

**Yang tidak dapat ditutup dari sisi kode:** seluruh perlindungan di atas
tidak berarti bila token dikirim lewat HTTP biasa. Autentikasi berbasis
token mensyaratkan **HTTPS** saat aplikasi tidak lagi berjalan di
`localhost`.

---

## Pengujian Manual

```bash
B=http://localhost:3001/api/v1
J="Content-Type: application/json"

# Register
curl -i -X POST $B/auth/register -H "$J" \
  -d '{"username":"zelvia","email":"zelvia@mail.com","password":"rahasia123"}'

# Password lemah ditolak (422)
curl -X POST $B/auth/register -H "$J" \
  -d '{"username":"budi","email":"budi@mail.com","password":"password123"}'

# Akses tanpa token → 401 + WWW-Authenticate
curl -i $B/students

# Login salah vs username tak ada → pesan HARUS sama persis
curl -X POST $B/auth/login -H "$J" -d '{"username":"zelvia","password":"salah"}'
curl -X POST $B/auth/login -H "$J" -d '{"username":"tidakada","password":"salah"}'

# Login benar
curl -X POST $B/auth/login -H "$J" \
  -d '{"username":"zelvia","password":"rahasia123"}'

# Pakai access token (ganti <TOKEN>)
curl $B/auth/me -H "Authorization: Bearer <TOKEN>"
curl $B/students -H "Authorization: Bearer <TOKEN>"

# Refresh, lalu pakai refresh token lama sekali lagi → 401
curl -X POST $B/auth/refresh -H "$J" -d '{"refresh_token":"<REFRESH>"}'
curl -X POST $B/auth/refresh -H "$J" -d '{"refresh_token":"<REFRESH>"}'

# Brute force: 6 login gagal berturut-turut → yang ke-6 harus 429
for i in 1 2 3 4 5 6; do
  curl -s -o /dev/null -w "%{http_code}\n" -X POST $B/auth/login -H "$J" \
    -d '{"username":"zelvia","password":"salah"}'
done
```

Bukti bahwa JWT bukan enkripsi (payload dapat dibaca siapa saja):

```bash
echo '<bagian_tengah_access_token>' | base64 -d 2>/dev/null; echo
```

---

## Kesimpulan

Pertemuan 5 menambahkan lapisan authentication pada `api-students` tanpa
mengubah struktur Clean Architecture Pertemuan 4:

1. Password disimpan sebagai hash bcrypt (cost 12), tidak pernah plain text.
2. Login menerbitkan pasangan access token (JWT, 15 menit) dan refresh
   token (acak, 7 hari, disimpan sebagai hash).
3. Refresh token dirotasi setiap dipakai dan dapat dicabut kapan saja.
4. Seluruh endpoint `students` kini wajib membawa access token yang sah.
5. Kerentanan umum (algorithm confusion, secret lemah, brute force, user
   enumeration, mass assignment, kebocoran password lewat response, CORS
   longgar, payload raksasa) sudah ditutup dan dapat dibuktikan lewat
   pengujian manual di atas.
