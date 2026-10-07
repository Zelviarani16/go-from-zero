package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"siakad-mini/app/model"
	"siakad-mini/app/repository"
	"siakad-mini/helper"
)

type EnrollmentService struct {
	enrollments repository.EnrollmentRepository
	courses     repository.CourseRepository
	students    repository.StudentRepository
}

func NewEnrollmentService(
	enrollments repository.EnrollmentRepository,
	courses repository.CourseRepository,
	students repository.StudentRepository,
) *EnrollmentService {
	return &EnrollmentService{enrollments: enrollments, courses: courses, students: students}
}

var (
	errEnrollmentDuplicate = errors.New("mata kuliah sudah pernah diambil pada tahun akademik ini")
	errQuotaFull           = errors.New("kuota mata kuliah sudah penuh")
	errSKSExceeded         = errors.New("total SKS melebihi batas")
)

// ---------- POST /enrollments (mahasiswa) ----------
func (s *EnrollmentService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	current, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("Belum terautentikasi")
	}

	var req model.CreateEnrollmentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("Body harus berupa JSON yang valid")
	}
	req.TahunAkademik = strings.TrimSpace(req.TahunAkademik)
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	student, err := s.students.FindByUserID(ctx, current.UserID)
	if err != nil {
		return helper.Forbidden("Akun ini tidak terhubung ke data mahasiswa")
	}

	var created model.Enrollment
	err = s.enrollments.WithTx(ctx, func(tx pgx.Tx) error {
		course, err := s.courses.FindByIDForUpdate(ctx, tx, req.CourseID)
		if err != nil {
			return err
		}

		exists, err := s.enrollments.ExistsForYear(ctx, tx, student.ID, course.ID, req.TahunAkademik)
		if err != nil {
			return err
		}
		if exists {
			return errEnrollmentDuplicate
		}

		terisi, err := s.courses.CountEnrolled(ctx, tx, course.ID)
		if err != nil {
			return err
		}
		if terisi >= course.Kuota {
			return errQuotaFull
		}

		currentSKS, err := s.enrollments.SumSKSForYear(ctx, tx, student.ID, req.TahunAkademik)
		if err != nil {
			return err
		}
		maxSKS := helper.ComputeMaxSKS(student.IPKTerakhir)
		if currentSKS+course.SKS > maxSKS {
			sisa := maxSKS - currentSKS
			if sisa < 0 {
				sisa = 0
			}
			return fmt.Errorf("%w: sisa SKS Anda %d, mata kuliah ini %d SKS", errSKSExceeded, sisa, course.SKS)
		}

		created, err = s.enrollments.Insert(ctx, tx, model.Enrollment{
			StudentID: student.ID, CourseID: course.ID, TahunAkademik: req.TahunAkademik,
		})
		return err
	})
	if err != nil {
		return translateEnrollmentError(err)
	}

	return helper.Created(c, "Mata kuliah berhasil ditambahkan ke KRS", created)
}

// ---------- DELETE /enrollments/{id} (mahasiswa, milik sendiri) ----------
func (s *EnrollmentService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	current, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("Belum terautentikasi")
	}
	id, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}

	student, err := s.students.FindByUserID(ctx, current.UserID)
	if err != nil {
		return helper.Forbidden("Akun ini tidak terhubung ke data mahasiswa")
	}

	enrollment, err := s.enrollments.FindByID(ctx, id)
	if err != nil {
		return translateEnrollmentError(err)
	}
	if enrollment.StudentID != student.ID {
		return helper.Forbidden("KRS ini milik mahasiswa lain")
	}

	if err := s.enrollments.Delete(ctx, id); err != nil {
		return translateEnrollmentError(err)
	}
	return helper.NoContent(c)
}

func translateEnrollmentError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return helper.NotFound("Mata kuliah atau KRS tidak ditemukan")
	case errors.Is(err, repository.ErrDuplicate), errors.Is(err, errEnrollmentDuplicate):
		return helper.Conflict(errEnrollmentDuplicate.Error())
	case errors.Is(err, errQuotaFull):
		return helper.Validation(map[string][]string{"course_id": {"Kuota mata kuliah sudah penuh"}})
	case errors.Is(err, errSKSExceeded):
		return helper.Validation(map[string][]string{"course_id": {err.Error()}})
	default:
		return helper.Internal(err)
	}
}
