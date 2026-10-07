package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound       = errors.New("data tidak ditemukan")
	ErrDuplicate      = errors.New("data sudah ada")
	ErrDuplicateEmail = errors.New("email sudah terdaftar")
	ErrDuplicateNIM   = errors.New("NIM sudah terdaftar")
)

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
