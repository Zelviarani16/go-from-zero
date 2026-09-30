package helper

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
)

const (
	defaultLimit = 10
	maxLimit     = 100
)

func RequestContext(c *fiber.Ctx) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.UserContext(), 5*time.Second)
}

func RequestID(c *fiber.Ctx) string {
	id, _ := c.Locals("requestid").(string)
	return id
}

func ParamID(c *fiber.Ctx) (int, bool) {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id < 1 {
		return 0, false
	}
	return id, true
}

func ParseCursorQuery(c *fiber.Ctx) (model.CursorQuery, error) {
	q := model.CursorQuery{
		Limit:  c.QueryInt("limit", defaultLimit),
		Search: strings.TrimSpace(c.Query("search")),
	}

	// Batas atas limit ditegakkan DI SINI, sebelum query dibuat.
	if q.Limit < 1 {
		q.Limit = defaultLimit
	}
	if q.Limit > maxLimit {
		q.Limit = maxLimit
	}
	

	if raw := c.Query("is_active"); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return q, BadRequest("is_active harus berupa true atau false")
		}
		q.IsActive = &v
	}

	if raw := c.Query("min_grade"); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return q, BadRequest("min_grade harus berupa angka")
		}
		q.MinGrade = &v
	}
	if raw := c.Query("max_grade"); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return q, BadRequest("max_grade harus berupa angka")
		}
		q.MaxGrade = &v
	}

	if raw := c.Query("cursor"); raw != "" {
		cur, err := DecodeCursor(raw)
		if err != nil {
			return q, BadRequest("cursor tidak valid")
		}
		q.After = &cur
	}
	return q, nil
}