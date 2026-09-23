# Modul 6 — Authorization & Role Based Access Control

Pertemuan 6 melanjutkan `latihan-fiber` dan `api-students` dari Modul 5
dengan menambahkan **Role Based Access Control (RBAC)**: skema
roles/permissions di database, `PermissionSet` yang dimuat sekali saat
aplikasi menyala, middleware `RequirePermission` untuk keputusan akses
yang tidak bergantung data, dan pemeriksaan kepemilikan (ownership) di
layer service untuk keputusan yang bergantung isi data.

**Tidak ada perubahan struktur Clean Architecture** dari modul-modul
sebelumnya. Perubahan Modul 6 murni menambah lapisan authorization di
atas authentication yang sudah ada sejak Modul 5.

---

## Struktur

```text
modul6/
├── latihan-fiber/      # Materi terbimbing — domain users, endpoint /users
└── api-students/       # Tugas Mandiri — domain students, endpoint /students
```

Kedua project independen satu sama lain: server, port, dan database
masing-masing terpisah.

| | latihan-fiber | api-students |
|---|---|---|
| Port | 3000 | 3001 |
| Database | `praktikum_backend` | `db_api_students` |
| Endpoint yang dijaga RBAC | `/users` | `/students` |
| Status | Materi terbimbing (Bagian B modul) | Tugas Mandiri (Bagian C modul) |

---

## Yang Ditambahkan pada Modul 6

1. **Skema RBAC** (`migrations/003_rbac.sql`) — tabel `roles`,
   `permissions`, `role_permissions`, plus `FOREIGN KEY` pada
   `users.role` agar hanya role yang dikenal dapat tersimpan.
2. **`helper/authz.go` — `PermissionSet`** — pemetaan role→permission
   dimuat sekali saat aplikasi menyala (bukan query per request), dengan
   prinsip **fail closed**: role/permission tak dikenal selalu
   menghasilkan `false`.
3. **`middleware/authz.go` — `RequirePermission`** — dipasang di file
   route untuk endpoint yang haknya bisa diputuskan tanpa menyentuh data
   (mis. `GET /students` — daftar seluruh data).
4. **Pemeriksaan kepemilikan di service** — untuk endpoint yang haknya
   bergantung isi data (mis. `GET /students/:id`), diperiksa lewat fungsi
   murni (`CanAccessUser` / `CanAccessStudent`) setelah data diambil,
   bukan di middleware.
5. Khusus `api-students`: `migrations/004_student_permissions.sql`
   menambahkan permission domain `student:*` dan kolom `owner_id` pada
   tabel `students`.

---

## Menjalankan

### latihan-fiber
```bash
cd latihan-fiber
psql -U postgres -d praktikum_backend -f migrations/003_rbac.sql
go run .
```

### api-students
```bash
cd api-students
psql -U postgres -d db_api_students -f migrations/003_rbac.sql
psql -U postgres -d db_api_students -f migrations/004_student_permissions.sql
go run .
```

Kedua project menolak menyala bila pemetaan permission gagal dimuat
(`os.Exit(1)`) — lihat log startup, harus muncul:
```json
{"level":"INFO","msg":"permission dimuat","roles":["admin","staff","user"]}
```

---

## Matriks Permission

### latihan-fiber (`/users`)
| Permission | admin | staff | user |
|---|---|---|---|
| `user:list` | ✔ | ✔ | – |
| `user:read:any` | ✔ | ✔ | – |
| `user:update:any` | ✔ | – | – |
| `user:delete` | ✔ | – | – |
| `role:assign` | ✔ | – | – |

### api-students (`/students`)
| Permission | admin | staff | user |
|---|---|---|---|
| `student:list` | ✔ | ✔ | – |
| `student:read:any` | ✔ | ✔ | – |
| `student:create` | ✔ | ✔ | – |
| `student:update:any` | ✔ | – | – |
| `student:delete` | ✔ | – | – |

Role `user` tidak memiliki permission apa pun — haknya hanya mengalir
dari kepemilikan (`owner_id` / `user_id` sama dengan dirinya sendiri).

---

## Status Code

| Status | Makna |
|---|---|
| 401 | Identitas belum diketahui (token tidak ada/kedaluwarsa/tidak sah) |
| 403 | Identitas diketahui, tapi haknya kurang |
| 422 | Permintaan valid secara hak akses, tapi melanggar aturan bisnis (mis. admin mencoba mengubah role dirinya sendiri) |

---

## Pengujian

Pengujian matriks hak akses (termasuk dua pengujian negatif — mass
assignment `owner_id` dan pengubahan data orang lain) dijalankan lewat
Postman Collection `Modul6_RBAC.postman_collection.json` +
`Modul6_RBAC.postman_environment.json`, tiap request membawa `pm.test()`
otomatis. Detail langkah dan bukti hasil ada di laporan `Tugas6_NIM.pdf`.

---

## Kesimpulan

Modul 6 menutup celah yang disadari sejak Modul 5: authentication yang
kuat tanpa authorization hanya memastikan penyerang "punya nama".
Kombinasi RBAC (middleware) + pemeriksaan kepemilikan (service) sekarang
menjawab dua pertanyaan berbeda — "boleh mengakses jenis endpoint ini?"
dan "boleh mengakses baris data yang ini?" — di tempat yang tepat
masing-masing.