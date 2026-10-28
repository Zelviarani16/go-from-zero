package service

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
	"api-students/app/repository"
	"api-students/helper"
)

const topTechnologiesLimit = 10

type PortfolioService struct {
	portfolios repository.PortfolioRepository
	students   repository.StudentRepository
	perms      *helper.PermissionSet
}

func NewPortfolioService(
	portfolios repository.PortfolioRepository,
	students repository.StudentRepository,
	perms *helper.PermissionSet,
) *PortfolioService {
	return &PortfolioService{portfolios: portfolios, students: students, perms: perms}
}

func (s *PortfolioService) authorize(c *fiber.Ctx, anyPermission string) (int, error) {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	current, ok := helper.CurrentUser(c)
	if !ok {
		return 0, helper.Unauthorized("belum terautentikasi")
	}
	studentID, valid := helper.ParamID(c)
	if !valid {
		return 0, helper.BadRequest("id harus berupa angka positif")
	}
	student, err := s.students.FindByID(ctx, studentID)
	if err != nil {
		return 0, translateError(err, "mahasiswa")
	}
	if !CanAccessStudent(current, ownerIDOf(student), s.perms, anyPermission) {
		return 0, helper.Forbidden("tidak berhak mengakses portofolio mahasiswa lain")
	}
	return studentID, nil
}

func (s *PortfolioService) Get(c *fiber.Ctx) error {
	studentID, err := s.authorize(c, "student:read:any")
	if err != nil {
		return err
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	portfolio, err := s.portfolios.FindByStudent(ctx, studentID)
	if err != nil {
		return translatePortfolioError(err)
	}
	return helper.Success(c, fiber.StatusOK, "portofolio ditemukan", portfolio)
}

func (s *PortfolioService) Replace(c *fiber.Ctx) error {
	studentID, err := s.authorize(c, "student:update:any")
	if err != nil {
		return err
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.ReplacePortfolioRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	req.Headline = strings.TrimSpace(req.Headline)
	req.Bio = strings.TrimSpace(req.Bio)
	for i := range req.Projects {
		req.Projects[i].Title = strings.TrimSpace(req.Projects[i].Title)
		req.Projects[i].URL = strings.TrimSpace(req.Projects[i].URL)
		req.Projects[i].Technologies = NormalizeList(req.Projects[i].Technologies)
	}
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	projects := make([]model.Project, 0, len(req.Projects))
	for _, p := range req.Projects {
		projects = append(projects, toProject(p))
	}
	certs := make([]model.Certificate, 0, len(req.Certificates))
	for _, cr := range req.Certificates {
		date, err := ParseCertificateDate(cr.Date)
		if err != nil {
			return helper.Validation(map[string]string{"date": "format tanggal harus 2006-01-02 (contoh 2025-03-09)"})
		}
		certs = append(certs, model.Certificate{
			Name: strings.TrimSpace(cr.Name), Issuer: strings.TrimSpace(cr.Issuer), Date: date,
		})
	}

	saved, err := s.portfolios.Replace(ctx, model.Portfolio{
		StudentID: studentID, Headline: req.Headline, Bio: req.Bio,
		Projects: projects, Certificates: certs,
	})
	if err != nil {
		return translatePortfolioError(err)
	}
	return helper.Success(c, fiber.StatusOK, "portofolio berhasil disimpan", saved)
}

func (s *PortfolioService) AddProject(c *fiber.Ctx) error {
	studentID, err := s.authorize(c, "student:update:any")
	if err != nil {
		return err
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.ProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	req.Title = strings.TrimSpace(req.Title)
	req.URL = strings.TrimSpace(req.URL)
	req.Technologies = NormalizeList(req.Technologies)
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	updated, err := s.portfolios.AddProject(ctx, studentID, toProject(req))
	if err != nil {
		return translatePortfolioError(err)
	}
	return helper.Created(c, "proyek berhasil ditambahkan", updated,
		"/api/v1/students/"+strconv.Itoa(studentID)+"/portfolio")
}

func (s *PortfolioService) RemoveProject(c *fiber.Ctx) error {
	studentID, err := s.authorize(c, "student:update:any")
	if err != nil {
		return err
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	if _, err := s.portfolios.RemoveProject(ctx, studentID, c.Params("projectId")); err != nil {
		return translatePortfolioError(err)
	}
	return helper.NoContent(c)
}

func (s *PortfolioService) TopTechnologies(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	stats, err := s.portfolios.TopTechnologies(ctx, topTechnologiesLimit)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "statistik teknologi berhasil diambil", stats)
}

func toProject(r model.ProjectRequest) model.Project {
	return model.Project{Title: r.Title, Technologies: r.Technologies, URL: r.URL, Year: r.Year}
}

func translatePortfolioError(err error) error {
	switch {
	case errors.Is(err, repository.ErrInvalidID):
		return helper.BadRequest("id proyek tidak valid")
	case errors.Is(err, repository.ErrNotFound):
		return helper.NotFound("portofolio belum dibuat, buat dengan PUT /students/:id/portfolio")
	case errors.Is(err, repository.ErrProjectNotFound):
		return helper.NotFound("proyek tidak ditemukan")
	case errors.Is(err, repository.ErrProjectLimit):
		return helper.NewError(fiber.StatusConflict, "PROJECT_LIMIT",
			"jumlah proyek sudah mencapai batas "+strconv.Itoa(repository.MaxProjectsPerPortfolio))
	default:
		return helper.Internal(err)
	}
}
