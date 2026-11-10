package model

import "time"

type Cursor struct {
	CreatedAt time.Time
	ID        int
}

type CursorQuery struct {
	Limit    int
	After    *Cursor // nil = halaman pertama
	Search   string
	IsActive *bool
}

// Tanpa Total dan TotalPages: keduanya butuh COUNT(*) atas seluruh tabel.
type CursorMeta struct {
	Limit      int    `json:"limit"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}