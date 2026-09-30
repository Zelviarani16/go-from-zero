package config

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-students/app/model"
	"api-students/app/service"
	"api-students/helper"
	"api-students/middleware"
	"api-students/route"
)

func NewApp(logger *slog.Logger, pool *pgxpool.Pool, jwtManager *helper.JWTManager, permissions *helper.PermissionSet, studentService *service.StudentService, authService *service.AuthService) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      GetEnv("APP_NAME", "Tugas Mandiri - api-students"),
		ErrorHandler: newErrorHandler(logger),
		BodyLimit:    1 * 1024 * 1024, // 1 MB
	})

	middleware.Register(app, logger, GetEnv("ALLOWED_ORIGINS", ""))
	route.Register(app, route.Dependencies{
		Pool:           pool,
		JWT:            jwtManager,
		Permissions:    permissions,
		StudentService: studentService,
		AuthService:    authService,
	})

	// Route yang tidak dikenal ikut melewati jalur yang sama: mengembalikan
	// error, lalu ErrorHandler yang membentuk response-nya.
	app.Use(func(c *fiber.Ctx) error {
		return helper.NotFound("endpoint tidak ditemukan")
	})

	return app
}

// newErrorHandler adalah SATU-SATUNYA tempat error berubah menjadi
// response HTTP di seluruh aplikasi.
func newErrorHandler(logger *slog.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		requestID := helper.RequestID(c)

		var appErr *helper.AppError
		var fiberErr *fiber.Error
		switch {
		case errors.As(err, &appErr):
			// Kegagalan yang sudah kita rencanakan.
		case errors.Is(err, fiber.ErrRequestEntityTooLarge):
			appErr = &helper.AppError{
				Status:  fiber.StatusRequestEntityTooLarge,
				Code:    "PAYLOAD_TOO_LARGE",
				Message: "ukuran body melebihi batas yang diizinkan",
			}
		case errors.As(err, &fiberErr):
			// Error bawaan Fiber (mis. 405 Method Not Allowed).
			appErr = &helper.AppError{
				Status: fiberErr.Code, Code: "HTTP_ERROR",
				Message: fiberErr.Message,
			}
		default:
			// Kegagalan yang tidak kita duga.
			appErr = helper.Internal(err)
		}

		// Tingkat log ditentukan oleh SIAPA yang salah, bukan seberapa
		// mengganggu kegagalannya:
		//   5xx = sistem kita rusak      -> Error, lengkap dengan penyebab.
		//   4xx = pemakai API yang salah -> Warn.
		// Bila tertukar, pemantauan berteriak setiap ada salah ketik URL dan
		// diam ketika database benar-benar mati.
		//
		// err.Error() dipakai (bukan appErr.cause) karena cause sengaja
		// tidak diekspor: hanya package helper yang boleh membacanya.
		if appErr.Status >= fiber.StatusInternalServerError {
			logger.Error("request_failed",
				slog.String("request_id", requestID),
				slog.String("path", c.Path()),
				slog.String("code", appErr.Code),
				slog.Int("status", appErr.Status),
				slog.String("error", err.Error()))
		} else {
			logger.Warn("request_rejected",
				slog.String("request_id", requestID),
				slog.String("path", c.Path()),
				slog.String("code", appErr.Code),
				slog.Int("status", appErr.Status))
		}

		return c.Status(appErr.Status).JSON(model.ErrorResponse{
			Success:   false,
			Code:      appErr.Code,
			Message:   appErr.Message,
			Fields:    appErr.Fields,
			RequestID: requestID,
		})
	}
}
