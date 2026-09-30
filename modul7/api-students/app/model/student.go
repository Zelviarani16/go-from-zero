package model

import "time"

type Student struct {
	ID        int       `json:"id"`
	NIM       string    `json:"nim"`
	Name      string    `json:"name"`
	Grade     float64   `json:"grade"`
	IsActive  bool      `json:"is_active"`
	OwnerID   *int      `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Grade tanpa "required": untuk angka, required menolak 0, padahal 0.0 sah.
type CreateStudentRequest struct {
	NIM   string  `json:"nim" validate:"required,nim"`
	Name  string  `json:"name" validate:"required,min=2,max=100"`
	Grade float64 `json:"grade" validate:"min=0,max=4"`
}

type ReplaceStudentRequest struct {
	Name     string  `json:"name" validate:"required,min=2,max=100"`
	Grade    float64 `json:"grade" validate:"min=0,max=4"`
	IsActive bool    `json:"is_active"`
}

type PatchStudentRequest struct {
	Name     *string  `json:"name,omitempty" validate:"omitnil,min=2,max=100"`
	Grade    *float64 `json:"grade,omitempty" validate:"omitnil,min=0,max=4"`
	IsActive *bool    `json:"is_active,omitempty"`
}

type WebResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Meta    any    `json:"meta,omitempty"`
}

type ErrorResponse struct {
	Success   bool              `json:"success"`
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}