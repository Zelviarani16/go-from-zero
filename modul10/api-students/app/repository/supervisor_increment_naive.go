//go:build naive

package repository

import (
	"context"
	"fmt"

	"api-students/app/model"
)

func (r *supervisorPostgresRepository) IncrementSupervised(ctx context.Context, id int) (model.Supervisor, error) {
	s, err := r.FindByID(ctx, id)
	if err != nil {
		return model.Supervisor{}, err
	}
	if s.SupervisedCount >= s.Quota {
		return model.Supervisor{}, ErrSupervisorFull
	}
	s, err = scanSupervisor(r.db.QueryRow(ctx,
		`UPDATE supervisors SET supervised_count = $1 WHERE id = $2
		 RETURNING `+supervisorColumns, s.SupervisedCount+1, id))
	if err != nil {
		return model.Supervisor{}, fmt.Errorf("menambah jumlah bimbingan: %w", err)
	}
	return s, nil
}
