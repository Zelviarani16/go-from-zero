package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"api-students/app/model"
)

var (
	ErrSupervisorFull    = errors.New("kuota pembimbing sudah penuh")
	ErrAlreadySupervised = errors.New("mahasiswa sudah memiliki pembimbing")
	ErrNotSupervised     = errors.New("mahasiswa belum memiliki pembimbing")
	ErrVersionConflict   = errors.New("data sudah diubah pihak lain")
	ErrQuotaBelowFilled  = errors.New("kuota lebih kecil dari jumlah bimbingan")
)

type SupervisorRepository interface {
	WithTx(tx DBTX) SupervisorRepository

	FindAll(ctx context.Context) ([]model.Supervisor, error)
	FindByID(ctx context.Context, id int) (model.Supervisor, error)
	FindSupervision(ctx context.Context, studentID int) (model.Supervision, error)

	InsertSupervision(ctx context.Context, studentID, supervisorID int) error
	MoveSupervision(ctx context.Context, studentID, toSupervisorID int) error

	LockSupervisors(ctx context.Context, ids ...int) error
	IncrementSupervised(ctx context.Context, id int) (model.Supervisor, error)
	DecrementSupervised(ctx context.Context, id int) error

	ReleaseStudent(ctx context.Context, studentID int) error

	UpdateQuota(ctx context.Context, id, quota, version int) (model.Supervisor, error)
}

const supervisorColumns = `id, name, quota, supervised_count, version, created_at`

type supervisorPostgresRepository struct{ db DBTX }

func NewSupervisorRepository(db DBTX) SupervisorRepository {
	return &supervisorPostgresRepository{db: db}
}

func (r *supervisorPostgresRepository) WithTx(tx DBTX) SupervisorRepository {
	return &supervisorPostgresRepository{db: tx}
}

func scanSupervisor(row pgx.Row) (model.Supervisor, error) {
	var s model.Supervisor
	err := row.Scan(&s.ID, &s.Name, &s.Quota, &s.SupervisedCount, &s.Version, &s.CreatedAt)
	return s, err
}

func (r *supervisorPostgresRepository) FindAll(ctx context.Context) ([]model.Supervisor, error) {
	rows, err := r.db.Query(ctx, "SELECT "+supervisorColumns+" FROM supervisors ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("mengambil daftar pembimbing: %w", err)
	}
	defer rows.Close()

	result := []model.Supervisor{}
	for rows.Next() {
		s, err := scanSupervisor(rows)
		if err != nil {
			return nil, fmt.Errorf("membaca row pembimbing: %w", err)
		}
		result = append(result, s)
	}
	return result, rows.Err()
}

func (r *supervisorPostgresRepository) FindByID(ctx context.Context, id int) (model.Supervisor, error) {
	s, err := scanSupervisor(r.db.QueryRow(ctx,
		"SELECT "+supervisorColumns+" FROM supervisors WHERE id = $1", id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Supervisor{}, ErrNotFound
		}
		return model.Supervisor{}, fmt.Errorf("mengambil pembimbing: %w", err)
	}
	return s, nil
}

func (r *supervisorPostgresRepository) FindSupervision(ctx context.Context, studentID int) (model.Supervision, error) {
	var v model.Supervision
	err := r.db.QueryRow(ctx,
		"SELECT student_id, supervisor_id, created_at FROM supervisions WHERE student_id = $1",
		studentID).Scan(&v.StudentID, &v.SupervisorID, &v.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Supervision{}, ErrNotSupervised
		}
		return model.Supervision{}, fmt.Errorf("mengambil data bimbingan: %w", err)
	}
	return v, nil
}

func (r *supervisorPostgresRepository) InsertSupervision(ctx context.Context, studentID, supervisorID int) error {
	_, err := r.db.Exec(ctx,
		"INSERT INTO supervisions (student_id, supervisor_id) VALUES ($1, $2)",
		studentID, supervisorID)
	if err != nil {
		if pgErrorCode(err) == codeUniqueViolation {
			return ErrAlreadySupervised
		}
		return fmt.Errorf("mencatat pembimbing: %w", err)
	}
	return nil
}

func (r *supervisorPostgresRepository) MoveSupervision(ctx context.Context, studentID, toSupervisorID int) error {
	tag, err := r.db.Exec(ctx,
		"UPDATE supervisions SET supervisor_id = $1 WHERE student_id = $2",
		toSupervisorID, studentID)
	if err != nil {
		return fmt.Errorf("memindahkan bimbingan: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotSupervised
	}
	return nil
}

func (r *supervisorPostgresRepository) LockSupervisors(ctx context.Context, ids ...int) error {
	rows, err := r.db.Query(ctx,
		"SELECT id FROM supervisors WHERE id = ANY($1) ORDER BY id FOR UPDATE", ids)
	if err != nil {
		return fmt.Errorf("mengunci pembimbing: %w", err)
	}
	defer rows.Close()

	found := 0
	for rows.Next() {
		found++
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("mengunci pembimbing: %w", err)
	}
	if found != len(ids) {
		return ErrNotFound
	}
	return nil
}

func (r *supervisorPostgresRepository) DecrementSupervised(ctx context.Context, id int) error {
	tag, err := r.db.Exec(ctx,
		"UPDATE supervisors SET supervised_count = supervised_count - 1 WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("mengurangi jumlah bimbingan: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *supervisorPostgresRepository) ReleaseStudent(ctx context.Context, studentID int) error {
	var supervisorID int
	err := r.db.QueryRow(ctx,
		"DELETE FROM supervisions WHERE student_id = $1 RETURNING supervisor_id",
		studentID).Scan(&supervisorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("melepas bimbingan: %w", err)
	}
	return r.DecrementSupervised(ctx, supervisorID)
}

func (r *supervisorPostgresRepository) UpdateQuota(ctx context.Context, id, quota, version int) (model.Supervisor, error) {
	s, err := scanSupervisor(r.db.QueryRow(ctx,
		`UPDATE supervisors SET quota = $1, version = version + 1
		 WHERE id = $2 AND version = $3 AND $1 >= supervised_count
		 RETURNING `+supervisorColumns, quota, id, version))
	if err == nil {
		return s, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.Supervisor{}, fmt.Errorf("mengubah kuota pembimbing: %w", err)
	}
	current, findErr := r.FindByID(ctx, id)
	if findErr != nil {
		return model.Supervisor{}, findErr
	}
	if current.Version != version {
		return model.Supervisor{}, ErrVersionConflict
	}
	return model.Supervisor{}, ErrQuotaBelowFilled
}
