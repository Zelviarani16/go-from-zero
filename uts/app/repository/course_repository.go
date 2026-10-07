package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"siakad-mini/app/model"
)

type CourseRepository interface {
	List(ctx context.Context, q model.CourseListQuery) ([]model.Course, error)
	FindByIDForUpdate(ctx context.Context, tx pgx.Tx, id int) (model.Course, error)
	CountEnrolled(ctx context.Context, tx pgx.Tx, courseID int) (int, error)
}

type coursePostgresRepository struct {
	pool *pgxpool.Pool
}

func NewCourseRepository(pool *pgxpool.Pool) CourseRepository {
	return &coursePostgresRepository{pool: pool}
}

const courseSelectWithCount = `
	SELECT c.id, c.kode_mk, c.nama_mk, c.sks, c.semester, c.kuota,
	       COALESCE(COUNT(e.id), 0) AS terisi
	FROM courses c
	LEFT JOIN enrollments e ON e.course_id = c.id`

func (r *coursePostgresRepository) List(ctx context.Context, q model.CourseListQuery) ([]model.Course, error) {
	args := []any{}
	where := " WHERE 1 = 1"
	if q.Semester != 0 {
		args = append(args, q.Semester)
		where += fmt.Sprintf(" AND c.semester = $%d", len(args))
	}
	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND (c.kode_mk ILIKE $%d OR c.nama_mk ILIKE $%d)", len(args), len(args))
	}

	query := courseSelectWithCount + where + " GROUP BY c.id ORDER BY c.kode_mk ASC"
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("mengambil daftar mata kuliah: %w", err)
	}
	defer rows.Close()

	result := []model.Course{}
	for rows.Next() {
		var c model.Course
		if err := rows.Scan(&c.ID, &c.KodeMK, &c.NamaMK, &c.SKS, &c.Semester, &c.Kuota, &c.Terisi); err != nil {
			return nil, fmt.Errorf("membaca mata kuliah: %w", err)
		}
		c.SisaKuota = c.Kuota - c.Terisi
		if q.Available && c.SisaKuota <= 0 {
			continue
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

func (r *coursePostgresRepository) FindByIDForUpdate(ctx context.Context, tx pgx.Tx, id int) (model.Course, error) {
	var c model.Course
	err := tx.QueryRow(ctx,
		"SELECT id, kode_mk, nama_mk, sks, semester, kuota FROM courses WHERE id = $1 FOR UPDATE", id,
	).Scan(&c.ID, &c.KodeMK, &c.NamaMK, &c.SKS, &c.Semester, &c.Kuota)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Course{}, ErrNotFound
	}
	if err != nil {
		return model.Course{}, fmt.Errorf("mengunci mata kuliah: %w", err)
	}
	return c, nil
}

func (r *coursePostgresRepository) CountEnrolled(ctx context.Context, tx pgx.Tx, courseID int) (int, error) {
	var total int
	err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM enrollments WHERE course_id = $1", courseID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("menghitung peserta mata kuliah: %w", err)
	}
	return total, nil
}
