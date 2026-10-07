package config

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"siakad-mini/app/service"
	"siakad-mini/helper"
	"siakad-mini/middleware"
	"siakad-mini/route"
)

type Services struct {
	Auth       *service.AuthService
	Student    *service.StudentService
	Course     *service.CourseService
	Enrollment *service.EnrollmentService
}

func NewApp(logger *slog.Logger, pool *pgxpool.Pool, jwtManager *helper.JWTManager, svc Services) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      GetEnv("APP_NAME", "SIAKAD Mini"),
		ErrorHandler: newErrorHandler(logger),
		BodyLimit:    1 * 1024 * 1024,
	})

	middleware.Register(app, logger, GetEnv("ALLOWED_ORIGINS", ""))
	route.Register(app, route.Dependencies{
		Pool: pool, JWT: jwtManager,
		AuthService: svc.Auth, StudentService: svc.Student,
		CourseService: svc.Course, EnrollmentService: svc.Enrollment,
	})

	app.Use(func(c *fiber.Ctx) error {
		return helper.NotFound("Endpoint tidak ditemukan")
	})

	return app
}

func newErrorHandler(logger *slog.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		var appErr *helper.AppError
		var fiberErr *fiber.Error
		switch {
		case errors.As(err, &appErr):
		case errors.As(err, &fiberErr):
			appErr = &helper.AppError{Status: fiberErr.Code, Message: fiberErr.Message}
		default:
			appErr = helper.Internal(err)
		}
		if appErr.Status >= fiber.StatusInternalServerError {
			logger.Error("request_failed",
				slog.String("path", c.Path()),
				slog.Int("status", appErr.Status),
				slog.String("error", err.Error()))
		} else {
			logger.Warn("request_rejected",
				slog.String("path", c.Path()),
				slog.Int("status", appErr.Status))
		}

		return c.Status(appErr.Status).JSON(helper.ErrorResponse{
			Success: false,
			Message: appErr.Message,
			Errors:  appErr.Errors,
		})
	}
}
