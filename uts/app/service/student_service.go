package service

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"siakad-mini/app/model"
	"siakad-mini/app/repository"
	"siakad-mini/helper"
)

type StudentService struct {
	repo repository.StudentRepository
}

func NewStudentService(repo repository.StudentRepository) *StudentService {
	return &StudentService{repo: repo}
}

// ---------- GET /students (admin) ----------
func (s *StudentService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	pg := helper.ParsePagination(c)
	q := model.StudentListQuery{
		Page: pg.Page, PerPage: pg.PerPage,
		Prodi:  strings.TrimSpace(c.Query("prodi")),
		Search: strings.TrimSpace(c.Query("search")),
	}
	if raw := c.Query("angkatan"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return helper.BadRequest("angkatan harus berupa angka")
		}
		q.Angkatan = v
	}
	if sort := c.Query("sort"); sort != "" {
		field := strings.TrimPrefix(sort, "-")
		if field != "nama" && field != "ipk_terakhir" {
			return helper.BadRequest("sort hanya menerima nama atau -ipk_terakhir")
		}
		q.SortField = field
		q.SortDesc = strings.HasPrefix(sort, "-")
	}

	rows, err := s.repo.List(ctx, q)
	if err != nil {
		return helper.Internal(err)
	}
	total, err := s.repo.Count(ctx, q)
	if err != nil {
		return helper.Internal(err)
	}
	lastPage := (total + q.PerPage - 1) / q.PerPage
	if lastPage < 1 {
		lastPage = 1
	}

	return helper.SuccessMeta(c, "Data mahasiswa berhasil diambil", rows, model.StudentListMeta{
		CurrentPage: q.Page, PerPage: q.PerPage, Total: total, LastPage: lastPage,
	})
}

// ---------- POST /students (admin) ----------
func (s *StudentService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.CreateStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("Body harus berupa JSON yang valid")
	}
	req.NIM = strings.TrimSpace(req.NIM)
	req.Nama = strings.TrimSpace(req.Nama)
	req.Email = strings.TrimSpace(req.Email)
	req.Prodi = strings.TrimSpace(req.Prodi)

	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	hashed, err := helper.HashPassword(req.NIM)
	if err != nil {
		return helper.Internal(err)
	}

	created, err := s.repo.CreateWithAccount(ctx, req.Email, hashed, model.Student{
		NIM: req.NIM, Nama: req.Nama, Prodi: req.Prodi,
		Angkatan: req.Angkatan, IPKTerakhir: req.IPKTerakhir,
	})
	if err != nil {
		return translateStudentError(err)
	}
	return helper.Created(c, "Mahasiswa berhasil ditambahkan", created)
}

// ---------- GET /students/{id} (admin, atau mahasiswa data sendiri) ----------
func (s *StudentService) Get(c *fiber.Ctx) error {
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

	student, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateStudentError(err)
	}
	if current.Role == "mahasiswa" && student.UserID != current.UserID {
		return helper.Forbidden("Tidak berhak mengakses data mahasiswa lain")
	}

	totalSKS, err := s.repo.TotalSKS(ctx, student.ID)
	if err != nil {
		return helper.Internal(err)
	}
	courses, err := s.repo.Courses(ctx, student.ID)
	if err != nil {
		return helper.Internal(err)
	}

	return helper.Success(c, fiber.StatusOK, "Detail mahasiswa berhasil diambil", model.StudentDetail{
		Student:  student,
		TotalSKS: totalSKS,
		BatasSKS: helper.ComputeMaxSKS(student.IPKTerakhir),
		Courses:  courses,
	})
}

// ---------- PUT /students/{id} (admin) ----------
func (s *StudentService) Replace(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}

	var req model.ReplaceStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("Body harus berupa JSON yang valid")
	}
	req.Nama = strings.TrimSpace(req.Nama)
	req.Prodi = strings.TrimSpace(req.Prodi)
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	updated, err := s.repo.Update(ctx, model.Student{
		ID: id, Nama: req.Nama, Prodi: req.Prodi, Angkatan: req.Angkatan, IPKTerakhir: req.IPKTerakhir,
	})
	if err != nil {
		return translateStudentError(err)
	}
	return helper.Success(c, fiber.StatusOK, "Data mahasiswa berhasil diperbarui", updated)
}

// ---------- DELETE /students/{id} (admin) ----------
func (s *StudentService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return translateStudentError(err)
	}
	return helper.NoContent(c)
}

func translateStudentError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return helper.NotFound("Mahasiswa tidak ditemukan")
	case errors.Is(err, repository.ErrDuplicateEmail):
		return helper.Validation(map[string][]string{"email": {"Email sudah terdaftar"}})
	case errors.Is(err, repository.ErrDuplicateNIM):
		return helper.Validation(map[string][]string{"nim": {"NIM sudah terdaftar"}})
	default:
		return helper.Internal(err)
	}
}
