package model

import "time"

type Student struct {
	ID          int        `json:"id"`
	UserID      int        `json:"user_id"`
	NIM         string     `json:"nim"`
	Nama        string     `json:"nama"`
	Prodi       string     `json:"prodi"`
	Angkatan    int        `json:"angkatan"`
	IPKTerakhir *float64   `json:"ipk_terakhir"`
	DeletedAt   *time.Time `json:"-"`
	CreatedAt   time.Time  `json:"created_at"`
}

type StudentDetail struct {
	Student
	TotalSKS int           `json:"total_sks"`
	BatasSKS int           `json:"batas_sks"`
	Courses  []CourseBrief `json:"mata_kuliah_diambil"`
}

type CourseBrief struct {
	ID            int    `json:"id"`
	KodeMK        string `json:"kode_mk"`
	NamaMK        string `json:"nama_mk"`
	SKS           int    `json:"sks"`
	TahunAkademik string `json:"tahun_akademik"`
}

// --- Request DTO ---

type CreateStudentRequest struct {
	NIM         string   `json:"nim" validate:"required,len=12,digits"`
	Nama        string   `json:"nama" validate:"required,min=3,max=150"`
	Email       string   `json:"email" validate:"required,email,max=120"`
	Prodi       string   `json:"prodi" validate:"required,min=3,max=100"`
	Angkatan    int      `json:"angkatan" validate:"required,angkatanwajar"`
	IPKTerakhir *float64 `json:"ipk_terakhir,omitempty" validate:"omitempty,min=0,max=4"`
}

type ReplaceStudentRequest struct {
	Nama        string   `json:"nama" validate:"required,min=3,max=150"`
	Prodi       string   `json:"prodi" validate:"required,min=3,max=100"`
	Angkatan    int      `json:"angkatan" validate:"required,angkatanwajar"`
	IPKTerakhir *float64 `json:"ipk_terakhir,omitempty" validate:"omitempty,min=0,max=4"`
}

type StudentListQuery struct {
	Page      int
	PerPage   int
	Prodi     string
	Angkatan  int
	Search    string
	SortField string // "nama" atau "ipk_terakhir"
	SortDesc  bool
}

type StudentListMeta struct {
	CurrentPage int `json:"current_page"`
	PerPage     int `json:"per_page"`
	Total       int `json:"total"`
	LastPage    int `json:"last_page"`
}
