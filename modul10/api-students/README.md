# api-students (Pertemuan 4–7 — Clean Architecture, Auth, RBAC & Advanced API)

> **Praktikum Pemrograman Backend Lanjut** | D4 Teknik Informatika – Fakultas Vokasi, Universitas Airlangga

Project berkelanjutan sejak Pertemuan 4 (Clean Architecture), ditambah
Pertemuan 5 (Authentication), Pertemuan 6 (Authorization & RBAC), hingga
Pertemuan 7 (Advanced API Design — konfirmasi kualitas kode).

Pada Modul 7, **tidak ada perubahan kode fungsional** di project ini.
Fokusnya adalah memvalidasi bahwa kode yang sudah dibangun sejak Modul 4 bebas
dari bug menggunakan `go vet`, dan seluruh *unit test* di *service layer* lulus (`go test`).
Ini merupakan implementasi Tujuan Pembelajaran #7 Modul 7: menemukan dan
memastikan kode yang ada sudah benar perilakunya.

---

## Keterkaitan dengan Tujuan Pembelajaran Modul 7

| # | Tujuan Pembelajaran | Status di `api-students` |
|---|---|---|
| 1 | Validasi deklaratif + custom rule | Sudah diterapkan sejak Modul 5–6 via `go-playground/validator` |
| 2 | `omitnil` untuk PATCH | Sudah diterapkan di `PATCH /students/:id` |
| 3 | Cursor Pagination | Belum diimplementasikan (tugas mandiri fokus di kualitas kode existing) |
| 4 | Content Negotiation | Belum diimplementasikan (idem) |
| 5 | ErrorHandler terpusat | Sudah diterapkan: semua error melewati satu handler |
| 6 | Kode error stabil + request_id | Sudah diterapkan sejak Modul 5 |
| 7 | Debug & konfirmasi kualitas kode | ✅ **Dikerjakan di Modul 7** — `go vet` bersih, `go test` lulus |

---

## Apa yang Dikerjakan di Modul 7

```powershell
cd api-students
go vet ./... ; go test ./...
```

**Hasil:**

| Perintah | Hasil | Keterangan |
|---|---|---|
| `go vet ./...` | Bersih | Tidak ada warning — kode bebas dari syntactical bug dan potensi kesalahan logika dasar |
| `go test ./...` | `ok api-students/app/service` | Unit test di service layer lulus semua. `[no test files]` di folder lain wajar |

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
│   │   └── role_repository.go                               (Pertemuan 6)
│   │       # LoadPermissions — membaca pemetaan role→permission dari DB
│   │
│   └── service/
│       ├── student_rules.go / student_service.go
│       ├── student_authz_rules.go                           (Pertemuan 6)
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
│   ├── jwt.go            # JWTManager: GenerateAccess & Parse (JWT HS256)
│   ├── context.go        # CurrentUser(c)
│   └── authz.go          # PermissionSet — fail closed: Can(), PermissionsOf(), KnownRoles()
│
├── middleware/
│   ├── middleware.go
│   ├── auth.go           # RequireAuth & LoginRateLimiter
│   └── authz.go          # RequirePermission — keputusan akses tanpa melihat data
│
├── migrations/
│   ├── 001_create_students.sql
│   ├── 002_auth.sql
│   ├── 003_rbac.sql      # table roles, permissions, role_permissions + FK users.role
│   └── 004_student_permissions.sql   # permission student:*, kolom owner_id
│
├── route/route.go
├── main.go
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

### Membuat file `.env`

```bash
cp .env.example .env
```

Isi `DB_PASSWORD`, lalu buat `JWT_SECRET` acak (>=32 karakter):

```bash
openssl rand -hex 32
# PowerShell: -join ((1..32) | ForEach-Object { '{0:x2}' -f (Get-Random -Max 256) })
```

---

## Variabel Environment

| Variabel | Kegunaan | Contoh |
|---|---|---|
| `APP_PORT` | Port server Fiber | `3001` |
| `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_NAME` / `DB_SSLMODE` | Koneksi PostgreSQL | — |
| `DB_PASSWORD` | Kata sandi basis data | *(isi sendiri, jangan commit)* |
| `JWT_SECRET` | Kunci JWT, minimal 32 karakter | hasil `openssl rand -hex 32` |
| `JWT_ACCESS_TTL_MINUTES` | Masa berlaku access token | `15` |
| `JWT_REFRESH_TTL_DAYS` | Masa berlaku refresh token | `7` |
| `ALLOWED_ORIGINS` | Origin CORS yang diizinkan | `http://localhost:5173` |

---

## Menjalankan Aplikasi

```bash
go mod tidy
go run .
```

Server berjalan pada `http://localhost:3001`. Log startup harus muncul:
```json
{"level":"INFO","msg":"permission dimuat","roles":["admin","staff","user"]}
```

---

## Menjalankan Unit Test

```powershell
go vet ./...
go test ./app/service/... -v
```

Test yang tersedia: `TestCheckPasswordStrength`, `TestValidateRegister`,
`TestValidateLogin` (domain auth); `TestCountTotalPages`,
`TestValidateCreate`, `TestApplyPatch` (domain students). Seluruh test
murni menguji business rules, tidak memerlukan Fiber maupun koneksi DB.

---

## Kontrak API

| Metode | Endpoint | Butuh Token? | Permission | Keterangan |
|---|---|---|---|---|
| GET | `/api/v1/health` | Tidak | – | Cek koneksi database |
| POST | `/api/v1/auth/register` | Tidak | – | 201, role selalu `"user"` |
| POST | `/api/v1/auth/login` | Tidak | – | Rate limit 5x/menit/IP |
| POST | `/api/v1/auth/refresh` | Tidak | – | Rotasi token |
| POST | `/api/v1/auth/logout` | Tidak | – | Selalu 200 |
| GET | `/api/v1/auth/me` | Ya | – | + daftar permission role |
| GET | `/api/v1/students` | Ya | `student:list` | Middleware |
| POST | `/api/v1/students` | Ya | `student:create` | `owner_id` dipaksa dari token |
| GET/PUT/PATCH | `/api/v1/students/:id` | Ya | pemilik atau `student:*:any` | Diperiksa di service |
| DELETE | `/api/v1/students/:id` | Ya | `student:delete` | Middleware |

---

## Matriks Permission (RBAC)

| Permission | admin | staff | user |
|---|---|---|---|
| `student:list` | v | v | – |
| `student:read:any` | v | v | – |
| `student:create` | v | v | – |
| `student:update:any` | v | – | – |
| `student:delete` | v | – | – |

Role `user` tidak memiliki permission — haknya hanya dari kepemilikan (`owner_id`).

---

## Kerentanan yang Ditutup

| Kerentanan | Penutup |
|---|---|
| Algorithm confusion | `JWTManager.Parse` memeriksa method HMAC secara eksplisit |
| Secret lemah | Aplikasi menolak menyala bila `JWT_SECRET` < 32 karakter |
| Brute force | `LoginRateLimiter` 5x/menit/IP |
| User enumeration | Pesan gagal login seragam + `VerifyDummyPassword` |
| Mass assignment (role) | `RegisterRequest` tidak punya field `role` |
| Mass assignment (owner_id) | `CreateStudentRequest` tidak punya field `owner_id` |
| Password bocor di response | `json:"-"` pada `model.User.Password` |
| Token tak dapat dicabut | Access token pendek; refresh token dirotasi |
| CORS longgar | `ALLOWED_ORIGINS` via environment |
| IDOR | `CanAccessStudent` memeriksa `owner_id` sebelum izinkan akses |
| Fail open | `PermissionSet.Can()` selalu `false` untuk kasus tak dikenal |

---

## Kesimpulan

Project ini berkembang dari Clean Architecture (Pertemuan 4) → Authentication
(Pertemuan 5) → Authorization RBAC (Pertemuan 6) → Konfirmasi kualitas kode
(Pertemuan 7). Tiap lapisan menjawab pertanyaan berbeda:

- "Kode ini terstruktur dengan baik?" (Modul 4)
- "Siapa Anda?" (Modul 5)
- "Anda boleh melakukan apa?" (Modul 6)
- "Apakah kode ini aman dan teruji?" (Modul 7)

Pada Modul 7, seluruh kode terbukti bersih dari `go vet` dan unit test
di service layer lulus tanpa kegagalan — memenuhi Tujuan Pembelajaran #7
Pertemuan 7: mengkonfirmasi kode yang sudah ada benar perilakunya.

---

## Pertemuan 10 (API dengan MongoDB)

Ditambahkan di atas kode Modul 9: portofolio mahasiswa di MongoDB (`student_portfolios`),
endpoint `/students/:id/portfolio`, `/students/:id/portfolio/projects`, `/portfolios/stats/technologies`,
`database/mongo.go`, health check dua database, dan mode `projects` pada alat uji beban.
Cara menjalankan ada di `../README.md`.
