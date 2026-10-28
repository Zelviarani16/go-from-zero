package service

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
	"api-students/app/repository"
	"api-students/helper"
)

type SupervisorService struct {
	supervisors repository.SupervisorRepository
	students    repository.StudentRepository
	tx          *repository.TxManager
}

func NewSupervisorService(
	supervisors repository.SupervisorRepository,
	students repository.StudentRepository,
	tx *repository.TxManager,
) *SupervisorService {
	return &SupervisorService{supervisors: supervisors, students: students, tx: tx}
}

var (
	errStudentMissing = errors.New("mahasiswa tidak ditemukan")
	errSameSupervisor = errors.New("pembimbing tujuan sama dengan pembimbing saat ini")
)

func (s *SupervisorService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	list, err := s.supervisors.FindAll(ctx)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "daftar pembimbing berhasil diambil", list)
}

func (s *SupervisorService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}
	supervisor, err := s.supervisors.FindByID(ctx, id)
	if err != nil {
		return translateSupervisionError(err)
	}
	return helper.Success(c, fiber.StatusOK, "pembimbing ditemukan", supervisor)
}

func (s *SupervisorService) Assign(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	supervisorID, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}
	var req model.AssignRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	var assigned model.Supervisor
	err := s.tx.WithTx(ctx, func(tx repository.DBTX) error {
		students := s.students.WithTx(tx)
		supervisors := s.supervisors.WithTx(tx)

		if err := students.LockByID(ctx, req.StudentID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return errStudentMissing
			}
			return err
		}

		var err error
		assigned, err = supervisors.IncrementSupervised(ctx, supervisorID)
		if err != nil {
			return err
		}

		return supervisors.InsertSupervision(ctx, req.StudentID, supervisorID)
	})
	if err != nil {
		return translateSupervisionError(err)
	}
	return helper.Created(c, "pembimbing berhasil ditetapkan", assigned,
		"/api/v1/supervisors/"+strconv.Itoa(supervisorID))
}

func (s *SupervisorService) Switch(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.SwitchRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	var joined model.Supervisor
	err := s.tx.WithTx(ctx, func(tx repository.DBTX) error {
		students := s.students.WithTx(tx)
		supervisors := s.supervisors.WithTx(tx)

		if err := students.LockByID(ctx, req.StudentID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return errStudentMissing
			}
			return err
		}

		current, err := supervisors.FindSupervision(ctx, req.StudentID)
		if err != nil {
			return err
		}
		if current.SupervisorID == req.ToSupervisorID {
			return errSameSupervisor
		}

		if err := supervisors.LockSupervisors(ctx, current.SupervisorID, req.ToSupervisorID); err != nil {
			return err
		}

		if err := supervisors.DecrementSupervised(ctx, current.SupervisorID); err != nil {
			return err
		}
		joined, err = supervisors.IncrementSupervised(ctx, req.ToSupervisorID)
		if err != nil {
			return err
		}

		return supervisors.MoveSupervision(ctx, req.StudentID, req.ToSupervisorID)
	})
	if err != nil {
		return translateSupervisionError(err)
	}
	return helper.Success(c, fiber.StatusOK, "pembimbing berhasil diganti", joined)
}

func (s *SupervisorService) UpdateQuota(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}
	var req model.UpdateSupervisorQuotaRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	updated, err := s.supervisors.UpdateQuota(ctx, id, req.Quota, req.Version)
	if err != nil {
		return translateSupervisionError(err)
	}
	return helper.Success(c, fiber.StatusOK, "kuota pembimbing berhasil diubah", updated)
}

func translateSupervisionError(err error) error {
	switch {
	case errors.Is(err, errStudentMissing):
		return helper.NotFound("mahasiswa tidak ditemukan")
	case errors.Is(err, repository.ErrNotFound):
		return helper.NotFound("pembimbing tidak ditemukan")
	case errors.Is(err, repository.ErrSupervisorFull):
		return helper.NewError(fiber.StatusConflict, "SUPERVISOR_FULL", "kuota pembimbing sudah penuh")
	case errors.Is(err, repository.ErrAlreadySupervised):
		return helper.NewError(fiber.StatusConflict, "ALREADY_SUPERVISED", "mahasiswa sudah memiliki pembimbing")
	case errors.Is(err, repository.ErrNotSupervised):
		return helper.NewError(fiber.StatusConflict, "NOT_SUPERVISED", "mahasiswa belum memiliki pembimbing")
	case errors.Is(err, errSameSupervisor):
		return helper.Validation(map[string]string{
			"to_supervisor_id": "tidak boleh sama dengan pembimbing saat ini",
		})
	case errors.Is(err, repository.ErrVersionConflict):
		return helper.NewError(fiber.StatusConflict, "VERSION_CONFLICT",
			"data pembimbing sudah diubah pihak lain, muat ulang lalu coba lagi")
	case errors.Is(err, repository.ErrQuotaBelowFilled):
		return helper.NewError(fiber.StatusConflict, "QUOTA_BELOW_SUPERVISED",
			"kuota tidak boleh lebih kecil dari jumlah bimbingan saat ini")
	default:
		return helper.Internal(err)
	}
}
