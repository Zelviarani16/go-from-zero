package main

import "time"

// Student adalah entitas utama, naik pangkat dari struct Student pertemuan 1.
// NIM ditambahkan sebagai penanda unik (unique identifier) selain ID numerik.
type Student struct {
	ID        int       `json:"id"`
	NIM       string    `json:"nim"`
	Name      string    `json:"name"`
	Grade     float64   `json:"grade"` // IPK, skala 0.0 - 4.0
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

// POST -- semua field wajib diisi (kecuali is_active, default true saat dibuat)
type CreateStudentRequest struct {
	NIM   string  `json:"nim"`
	Name  string  `json:"name"`
	Grade float64 `json:"grade"`
}

// PUT -- mengganti SELURUH isi, jadi field bertipe biasa dan semuanya wajib.
// NIM sengaja TIDAK ada di sini: NIM adalah identitas permanen mahasiswa,
// jadi tidak boleh berubah lewat endpoint update manapun (lihat README).
type ReplaceStudentRequest struct {
	Name     string  `json:"name"`
	Grade    float64 `json:"grade"`
	IsActive bool    `json:"is_active"`
}

// PATCH -- ubah sebagian, field bertipe pointer supaya "tidak dikirim" (nil)
// dapat dibedakan dari "dikirim bernilai kosong/nol".
type PatchStudentRequest struct {
	Name     *string  `json:"name,omitempty"`
	Grade    *float64 `json:"grade,omitempty"`
	IsActive *bool    `json:"is_active,omitempty"`
}

// Amplop baku untuk semua respons -- sama persis dengan latihan-fiber
// supaya konsisten dan mudah dipakai klien mana pun.
type WebResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Meta    *Meta  `json:"meta,omitempty"`
	Errors  any    `json:"errors,omitempty"`
}

type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type ListQuery struct {
	Page     int
	Limit    int
	Search   string
	Sort     string
	Order    string
	IsActive *bool
	MinGrade *float64
	MaxGrade *float64
}
