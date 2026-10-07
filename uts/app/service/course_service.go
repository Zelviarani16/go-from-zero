package service

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"siakad-mini/app/model"
	"siakad-mini/app/repository"
	"siakad-mini/helper"
)

type CourseService struct {
	repo repository.CourseRepository
}

func NewCourseService(repo repository.CourseRepository) *CourseService {
	return &CourseService{repo: repo}
}

// ---------- GET /courses (semua role) ----------
func (s *CourseService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	q := model.CourseListQuery{
		Search:    strings.TrimSpace(c.Query("search")),
		Available: c.Query("available") == "true",
	}
	if raw := c.Query("semester"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return helper.BadRequest("semester harus berupa angka")
		}
		q.Semester = v
	}

	rows, err := s.repo.List(ctx, q)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "Daftar mata kuliah berhasil diambil", rows)
}
