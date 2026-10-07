package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"siakad-mini/app/model"
)

type StudentRepository interface {
	List(ctx context.Context, q model.StudentListQuery) ([]model.Student, error)
	Count(ctx context.Context, q model.StudentListQuery) (int, error)
	FindByID(ctx context.Context, id int) (model.Student, error)
	FindByUserID(ctx context.Context, userID int) (model.Student, error)
	CreateWithAccount(ctx context.Context, email, hashedPassword string, s model.Student) (model.Student, error)
	Update(ctx context.Context, s model.Student) (model.Student, error)
	SoftDelete(ctx context.Context, id int) error
	TotalSKS(ctx context.Context, studentID int) (int, error)
	Courses(ctx context.Context, studentID int) ([]model.CourseBrief, error)
}

type studentPostgresRepository struct {
	pool *pgxpool.Pool
}

func NewStudentRepository(pool *pgxpool.Pool) StudentRepository {
	return &studentPostgresRepository{pool: pool}
}

const studentColumns = "id, user_id, nim, nama, prodi, angkatan, ipk_terakhir, deleted_at, created_at"

type rowScanner interface {
	Scan(dest ...any) error
}

func scanStudent(row rowScanner) (model.Student, error) {
	var s model.Student
	err := row.Scan(&s.ID, &s.UserID, &s.NIM, &s.Nama, &s.Prodi, &s.Angkatan, &s.IPKTerakhir, &s.DeletedAt, &s.CreatedAt)
	return s, err
}

func buildStudentFilter(q model.StudentListQuery) (string, []any) {
	args := []any{}
	where := " WHERE deleted_at IS NULL"
	if q.Prodi != "" {
		args = append(args, q.Prodi)
		where += fmt.Sprintf(" AND prodi = $%d", len(args))
	}
	if q.Angkatan != 0 {
		args = append(args, q.Angkatan)
		where += fmt.Sprintf(" AND angkatan = $%d", len(args))
	}
	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND (nim ILIKE $%d OR nama ILIKE $%d)", len(args), len(args))
	}
	return where, args
}

func (r *studentPostgresRepository) List(ctx context.Context, q model.StudentListQuery) ([]model.Student, error) {
	where, args := buildStudentFilter(q)

	orderBy := "nama ASC"
	switch {
	case q.SortField == "ipk_terakhir" && q.SortDesc:
		orderBy = "ipk_terakhir DESC NULLS LAST"
	case q.SortField == "ipk_terakhir":
		orderBy = "ipk_terakhir ASC NULLS LAST"
	case q.SortDesc:
		orderBy = "nama DESC"
	}

	args = append(args, q.PerPage, (q.Page-1)*q.PerPage)
	query := fmt.Sprintf(
		"SELECT %s FROM students%s ORDER BY %s LIMIT $%d OFFSET $%d",
		studentColumns, where, orderBy, len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("mengambil daftar mahasiswa: %w", err)
	}
	defer rows.Close()

	result := []model.Student{}
	for rows.Next() {
		s, err := scanStudent(rows)
		if err != nil {
			return nil, fmt.Errorf("membaca row mahasiswa: %w", err)
		}
		result = append(result, s)
	}
	return result, rows.Err()
}

func (r *studentPostgresRepository) Count(ctx context.Context, q model.StudentListQuery) (int, error) {
	where, args := buildStudentFilter(q)
	var total int
	query := fmt.Sprintf("SELECT COUNT(*) FROM students%s", where)
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("menghitung mahasiswa: %w", err)
	}
	return total, nil
}

func (r *studentPostgresRepository) FindByID(ctx context.Context, id int) (model.Student, error) {
	row := r.pool.QueryRow(ctx, "SELECT "+studentColumns+" FROM students WHERE id = $1 AND deleted_at IS NULL", id)
	s, err := scanStudent(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Student{}, ErrNotFound
	}
	if err != nil {
		return model.Student{}, fmt.Errorf("mencari mahasiswa: %w", err)
	}
	return s, nil
}

func (r *studentPostgresRepository) FindByUserID(ctx context.Context, userID int) (model.Student, error) {
	row := r.pool.QueryRow(ctx, "SELECT "+studentColumns+" FROM students WHERE user_id = $1 AND deleted_at IS NULL", userID)
	s, err := scanStudent(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Student{}, ErrNotFound
	}
	if err != nil {
		return model.Student{}, fmt.Errorf("mencari mahasiswa: %w", err)
	}
	return s, nil
}

func (r *studentPostgresRepository) CreateWithAccount(
	ctx context.Context, email, hashedPassword string, s model.Student,
) (model.Student, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.Student{}, fmt.Errorf("memulai transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var userID int
	err = tx.QueryRow(ctx,
		"INSERT INTO users (email, password, role) VALUES ($1, $2, 'mahasiswa') RETURNING id",
		email, hashedPassword,
	).Scan(&userID)
	if isUniqueViolation(err) {
		return model.Student{}, ErrDuplicateEmail
	}
	if err != nil {
		return model.Student{}, fmt.Errorf("membuat akun user: %w", err)
	}

	row := tx.QueryRow(ctx,
		`INSERT INTO students (user_id, nim, nama, prodi, angkatan, ipk_terakhir)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING `+studentColumns,
		userID, s.NIM, s.Nama, s.Prodi, s.Angkatan, s.IPKTerakhir,
	)
	created, err := scanStudent(row)
	if isUniqueViolation(err) {
		return model.Student{}, ErrDuplicateNIM
	}
	if err != nil {
		return model.Student{}, fmt.Errorf("membuat data mahasiswa: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Student{}, fmt.Errorf("commit transaction: %w", err)
	}
	return created, nil
}

func (r *studentPostgresRepository) Update(ctx context.Context, s model.Student) (model.Student, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE students SET nama = $1, prodi = $2, angkatan = $3, ipk_terakhir = $4
		 WHERE id = $5 AND deleted_at IS NULL
		 RETURNING `+studentColumns,
		s.Nama, s.Prodi, s.Angkatan, s.IPKTerakhir, s.ID,
	)
	updated, err := scanStudent(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Student{}, ErrNotFound
	}
	if err != nil {
		return model.Student{}, fmt.Errorf("memperbarui mahasiswa: %w", err)
	}
	return updated, nil
}

func (r *studentPostgresRepository) SoftDelete(ctx context.Context, id int) error {
	cmd, err := r.pool.Exec(ctx, "UPDATE students SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL", id)
	if err != nil {
		return fmt.Errorf("soft delete mahasiswa: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *studentPostgresRepository) TotalSKS(ctx context.Context, studentID int) (int, error) {
	var total *int
	err := r.pool.QueryRow(ctx,
		`SELECT SUM(c.sks) FROM enrollments e JOIN courses c ON c.id = e.course_id WHERE e.student_id = $1`,
		studentID,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("menghitung total sks: %w", err)
	}
	if total == nil {
		return 0, nil
	}
	return *total, nil
}

func (r *studentPostgresRepository) Courses(ctx context.Context, studentID int) ([]model.CourseBrief, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT c.id, c.kode_mk, c.nama_mk, c.sks, e.tahun_akademik
		 FROM enrollments e JOIN courses c ON c.id = e.course_id
		 WHERE e.student_id = $1 ORDER BY e.created_at DESC`, studentID)
	if err != nil {
		return nil, fmt.Errorf("mengambil mata kuliah mahasiswa: %w", err)
	}
	defer rows.Close()

	result := []model.CourseBrief{}
	for rows.Next() {
		var cb model.CourseBrief
		if err := rows.Scan(&cb.ID, &cb.KodeMK, &cb.NamaMK, &cb.SKS, &cb.TahunAkademik); err != nil {
			return nil, fmt.Errorf("membaca mata kuliah: %w", err)
		}
		result = append(result, cb)
	}
	return result, rows.Err()
}
