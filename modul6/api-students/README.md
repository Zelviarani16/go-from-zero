# api-students (Pertemuan 4–6 — Clean Architecture, Authentication & Authorization)

Project berkelanjutan sejak Pertemuan 4 (Clean Architecture), ditambah
Pertemuan 5 (Authentication) dan Pertemuan 6 (Authorization & RBAC).
Seluruh endpoint `students` kini wajib login (Pertemuan 5) **dan** hanya
dapat diakses sesuai role/kepemilikan data (Pertemuan 6).

**Tidak ada perubahan struktur Clean Architecture** sejak Pertemuan 4.
Pertemuan 5 menambah domain `auth`/`user`; Pertemuan 6 menambah lapisan
authorization (RBAC + ownership check) di atas keduanya.

---

## Struktur Berkas

```text
api-students/

├── app/
│   ├── model/
│   │   ├── student.go
│   │   ├── user.go
│   │   │   # entitas User (password TIDAK PERNAH ikut ter-serialize: json:"-")
│   │   └── auth.go
│   │       # RegisterRequest, LoginRequest, RefreshRequest,
│   │       # TokenPair, RefreshToken (row DB), AuthUser (isi klaim token),
│   │       # AssignRoleRequest                              (Pertemuan 6)
│   │
│   ├── repository/
│   │   ├── student_repository.go
│   │   │   # + UpdateRole                                   (Pertemuan 6)
│   │   ├── user_repository.go
│   │   ├── token_repository.go
│   │   └── role_repository.go                               BARU (Pertemuan 6)
│   │       # LoadPermissions — membaca pemetaan role→permission dari DB
│   │
│   └── service/
│       ├── student_rules.go / student_service.go
│       ├── student_authz_rules.go                           BARU (Pertemuan 6)
│       │   # CanAccessStudent — fungsi murni, pemeriksaan kepemilikan
│       ├── auth_rules.go / auth_rules_test.go / auth_service.go
│       └── student_rules_test.go
│
├── config/
│   └── app.go
│       # + menerima PermissionSet                           (Pertemuan 6)
│
├── helper/
│   ├── response.go / request.go
│   ├── security.go       # HashPassword & VerifyPassword (bcrypt), dst
│   ├── jwt.go             # JWTManager: GenerateAccess & Parse (JWT HS256)
│   ├── context.go         # CurrentUser(c)
│   └── authz.go                                             BARU (Pertemuan 6)
│       # PermissionSet — fail closed: Can(), PermissionsOf(), KnownRoles()
│
├── middleware/
│   ├── middleware.go
│   ├── auth.go            # RequireAuth & LoginRateLimiter
│   └── authz.go                                             BARU (Pertemuan 6)
│       # RequirePermission — keputusan akses tanpa melihat data
│
├── migrations/
│   ├── 001_create_students.sql
│   ├── 002_auth.sql
│   ├── 003_rbac.sql                                         BARU (Pertemuan 6)
│   │   # table roles, permissions, role_permissions + FK users.role
│   └── 004_student_permissions.sql                          BARU (Pertemuan 6)
│       # permission student:*, kolom owner_id pada students
│
├── route/route.go
│   # + RequirePermission pada endpoint students yang tak bergantung data
│
├── main.go
│   # + memuat PermissionSet sekali saat startup, os.Exit(1) bila gagal
│
├── .env / .env.example
└── README.md
```

---

## Menyiapkan Basis Data dari Nol

```bash
psql -U postgres -c "CREATE DATABASE db_api_students;"
psql -U postgres -d db_api_students -f migrations/001_create_students.sql
psql -U postgres -d db_api_students -f migrations/002_auth.sql
psql -U postgres -d db_api_students -f migrations/003_rbac.sql
psql -U postgres -d db_api_students -f migrations/004_student_permissions.sql
```

`003_rbac.sql` menambahkan tabel `roles`, `permissions`, `role_permissions`
serta mengunci `users.role` dengan `FOREIGN KEY`. `004_student_permissions.sql`
menambahkan permission domain `student:*` dan kolom `owner_id` pada
`students` (menandai siapa yang mendaftarkan data tersebut).

### Membuat file `.env`

```bash
cp .env.example .env
```

Isi `DB_PASSWORD`, lalu buat `JWT_SECRET` acak (≥32 karakter):

```bash
openssl rand -hex 32
```

> PowerShell tanpa `openssl`:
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

Aplikasi **menolak menyala** bila `JWT_SECRET` kosong/pendek, **dan**
menolak menyala bila pemetaan role→permission gagal dimuat dari database
(lihat `main.go`) — dua pengaman fail-closed dari Pertemuan 5 dan 6.

---

## Menjalankan Aplikasi

```bash
go mod tidy
go run .
```

Server berjalan pada `http://localhost:3001`. Perhatikan log startup,
harus muncul:
```json
{"level":"INFO","msg":"permission dimuat","roles":["admin","staff","user"]}
```

---

## Menjalankan Unit Test

```bash
go test ./app/service/... -v
```

Test yang tersedia: `TestCheckPasswordStrength`, `TestValidateRegister`,
`TestValidateLogin` (domain auth); `TestCountTotalPages`,
`TestValidateCreate`, `TestApplyPatch` (domain students). Seluruh test
murni menguji business rules, tidak memerlukan Fiber maupun koneksi DB.

---

## Kontrak API

| Metode | Endpoint | Butuh Token? | Permission/Kepemilikan | Keterangan |
|---|---|---|---|---|
| GET | `/api/v1/health` | Tidak | – | Cek koneksi database |
| POST | `/api/v1/auth/register` | Tidak | – | 201, role selalu `"user"` |
| POST | `/api/v1/auth/login` | Tidak | – | Rate limit 5x/menit/IP |
| POST | `/api/v1/auth/refresh` | Tidak (bawa `refresh_token`) | – | Rotasi token |
| POST | `/api/v1/auth/logout` | Tidak (bawa `refresh_token`) | – | Selalu 200 |
| GET | `/api/v1/auth/me` | Ya | – | + daftar permission milik role |
| GET | `/api/v1/students` | Ya | `student:list` | Middleware |
| POST | `/api/v1/students` | Ya | `student:create` | Middleware; `owner_id` dipaksa dari token |
| GET/PUT/PATCH | `/api/v1/students/:id` | Ya | pemilik **atau** `student:*:any` | Diperiksa di service |
| DELETE | `/api/v1/students/:id` | Ya | `student:delete` | Middleware |

---

## Alur Autentikasi & Authorization

```text
REGISTER  → POST /auth/register {username, email, password}
            → password di-hash (bcrypt), role dipaksa "user" → 201

LOGIN     → POST /auth/login {username, password}
            → access token (JWT, 15 menit, membawa klaim role)
              + refresh token (acak, 7 hari, disimpan sbg hash)

REQUEST   → GET /api/v1/students  Authorization: Bearer <access_token>
            → RequireAuth: identitas diketahui? (401 bila tidak)
            → RequirePermission: role punya izin jenis endpoint ini? (403 bila tidak)
            → [khusus /:id] CanAccessStudent: pemilik data, atau punya izin :any? (403 bila tidak)

EXPIRED   → 401 → POST /auth/refresh {refresh_token} → pasangan token baru
LOGOUT    → POST /auth/logout {refresh_token} → token dicabut
```

### Password: bcrypt, bukan SHA-256

bcrypt sengaja lambat dan menyisipkan salt acak (cost factor 12), berbeda
dari SHA-256 yang dirancang cepat dan rentan brute force. `model.User.Password`
memakai tag `json:"-"` sehingga tidak pernah ikut ter-serialize di response.

### Access Token vs Refresh Token

| | Access Token | Refresh Token |
|---|---|---|
| Bentuk | JWT (HS256) | String acak 32 byte |
| Masa berlaku | 15 menit | 7 hari |
| Disimpan di server? | Tidak | Ya, sebagai hash SHA-256 |
| Dapat dicabut seketika? | Tidak | Ya (rotasi tiap dipakai) |

### RBAC: Middleware vs Service

| | Middleware (`RequirePermission`) | Service (`CanAccessStudent`) |
|---|---|---|
| Menjawab | Boleh akses jenis endpoint ini? | Boleh akses baris data yang ini? |
| Butuh data? | Tidak | Ya — perlu tahu `owner_id` |
| Contoh | `GET /students` (list) | `GET /students/:id` (miliknya atau bukan) |

`PermissionSet.Can()` **fail closed**: role atau permission yang tidak
dikenal selalu menghasilkan `false`, termasuk untuk penerima `nil`.

---

## Middleware Perlindungan

| Middleware | Fungsi |
|---|---|
| `middleware.RequireAuth(jwt)` | Validasi Bearer token (signature + `exp` + `iss`), simpan identitas ke `c.Locals`. Gagal → 401. |
| `middleware.RequirePermission(perms, permission)` | Menolak role yang tidak punya permission tersebut → 403. Dipasang **setelah** `RequireAuth`. |
| `middleware.LoginRateLimiter()` | Maks. 5 percobaan login/menit/IP → 429 + `Retry-After`. |
| `corsPolicy` | Hanya origin dalam `ALLOWED_ORIGINS`. |
| `BodyLimit: 1 MB` | Menolak body terlalu besar. |

---

## Kerentanan yang Ditutup

| Kerentanan | Penutup |
|---|---|
| Algorithm confusion | `JWTManager.Parse` memeriksa method HMAC secara eksplisit |
| Secret lemah | Aplikasi menolak menyala bila `JWT_SECRET` < 32 karakter |
| Brute force | `LoginRateLimiter` 5x/menit/IP |
| User enumeration | Pesan gagal login sama persis + `VerifyDummyPassword` |
| Mass assignment (role) | `RegisterRequest` tidak punya field `role` |
| Mass assignment (owner_id) | `CreateStudentRequest` tidak punya field `owner_id` — diambil dari token |
| Password bocor di response | `json:"-"` pada `model.User.Password` |
| Token tak dapat dicabut | Access token berumur pendek; refresh token dapat dicabut/dirotasi |
| CORS longgar | `ALLOWED_ORIGINS` via environment |
| Broken access control (IDOR) | `CanAccessStudent` memeriksa `owner_id` sebelum mengizinkan akses baris data |
| Fail open pada authorization | `PermissionSet.Can()` selalu `false` untuk kasus tak dikenal |

**Yang tidak dapat ditutup dari sisi kode:** seluruh perlindungan ini
mensyaratkan **HTTPS** saat aplikasi tidak lagi berjalan di `localhost`.

---

## Kesimpulan

Project ini berkembang dari Clean Architecture (Pertemuan 4) → menambah
authentication (Pertemuan 5) → menambah authorization (Pertemuan 6).
Tiap lapisan menjawab pertanyaan berbeda: "kode ini terstruktur dengan
baik?" → "siapa Anda?" → "Anda boleh melakukan apa?" — dan authentication
yang kuat tanpa authorization hanya memastikan penyerang "punya nama".