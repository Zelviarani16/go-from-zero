package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"siakad-mini/app/model"
)

type EnrollmentRepository interface {
	WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error
	Insert(ctx context.Context, tx pgx.Tx, e model.Enrollment) (model.Enrollment, error)
	ExistsForYear(ctx context.Context, tx pgx.Tx, studentID, courseID int, tahunAkademik string) (bool, error)
	SumSKSForYear(ctx context.Context, tx pgx.Tx, studentID int, tahunAkademik string) (int, error)
	FindByID(ctx context.Context, id int) (model.Enrollment, error)
	Delete(ctx context.Context, id int) error
}

type enrollmentPostgresRepository struct {
	pool *pgxpool.Pool
}

func NewEnrollmentRepository(pool *pgxpool.Pool) EnrollmentRepository {
	return &enrollmentPostgresRepository{pool: pool}
}

func (r *enrollmentPostgresRepository) WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("memulai transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *enrollmentPostgresRepository) Insert(ctx context.Context, tx pgx.Tx, e model.Enrollment) (model.Enrollment, error) {
	var created model.Enrollment
	err := tx.QueryRow(ctx,
		`INSERT INTO enrollments (student_id, course_id, tahun_akademik)
		 VALUES ($1, $2, $3)
		 RETURNING id, student_id, course_id, tahun_akademik, created_at`,
		e.StudentID, e.CourseID, e.TahunAkademik,
	).Scan(&created.ID, &created.StudentID, &created.CourseID, &created.TahunAkademik, &created.CreatedAt)
	if isUniqueViolation(err) {
		return model.Enrollment{}, ErrDuplicate
	}
	if err != nil {
		return model.Enrollment{}, fmt.Errorf("menyimpan KRS: %w", err)
	}
	return created, nil
}

func (r *enrollmentPostgresRepository) ExistsForYear(
	ctx context.Context, tx pgx.Tx, studentID, courseID int, tahunAkademik string,
) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM enrollments WHERE student_id = $1 AND course_id = $2 AND tahun_akademik = $3)`,
		studentID, courseID, tahunAkademik,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("memeriksa duplikasi KRS: %w", err)
	}
	return exists, nil
}

func (r *enrollmentPostgresRepository) SumSKSForYear(
	ctx context.Context, tx pgx.Tx, studentID int, tahunAkademik string,
) (int, error) {
	var total *int
	err := tx.QueryRow(ctx,
		`SELECT SUM(c.sks) FROM enrollments e JOIN courses c ON c.id = e.course_id
		 WHERE e.student_id = $1 AND e.tahun_akademik = $2`,
		studentID, tahunAkademik,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("menghitung total sks tahun berjalan: %w", err)
	}
	if total == nil {
		return 0, nil
	}
	return *total, nil
}

func (r *enrollmentPostgresRepository) FindByID(ctx context.Context, id int) (model.Enrollment, error) {
	var e model.Enrollment
	err := r.pool.QueryRow(ctx,
		"SELECT id, student_id, course_id, tahun_akademik, created_at FROM enrollments WHERE id = $1", id,
	).Scan(&e.ID, &e.StudentID, &e.CourseID, &e.TahunAkademik, &e.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Enrollment{}, ErrNotFound
	}
	if err != nil {
		return model.Enrollment{}, fmt.Errorf("mencari KRS: %w", err)
	}
	return e, nil
}

func (r *enrollmentPostgresRepository) Delete(ctx context.Context, id int) error {
	cmd, err := r.pool.Exec(ctx, "DELETE FROM enrollments WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("menghapus KRS: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
