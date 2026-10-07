package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"siakad-mini/app/service"
	"siakad-mini/helper"
	"siakad-mini/middleware"
)

type Dependencies struct {
	Pool              *pgxpool.Pool
	JWT               *helper.JWTManager
	AuthService       *service.AuthService
	StudentService    *service.StudentService
	CourseService     *service.CourseService
	EnrollmentService *service.EnrollmentService
}

func Register(app *fiber.App, d Dependencies) {
	api := app.Group("/api/v1")

	api.Get("/health", func(c *fiber.Ctx) error {
		ctx, cancel := helper.RequestContext(c)
		defer cancel()
		if err := d.Pool.Ping(ctx); err != nil {
			return helper.Internal(err)
		}
		return helper.Success(c, fiber.StatusOK, "Server dan database sehat", nil)
	})

	auth := api.Group("/auth")
	auth.Post("/login", middleware.LoginRateLimiter(), d.AuthService.Login)
	auth.Get("/me", middleware.RequireAuth(d.JWT), d.AuthService.Me)

	students := api.Group("/students", middleware.RequireAuth(d.JWT))
	students.Get("/", middleware.RequireRole("admin"), d.StudentService.List)
	students.Post("/", middleware.RequireRole("admin"), d.StudentService.Create)
	students.Get("/:id", d.StudentService.Get)
	students.Put("/:id", middleware.RequireRole("admin"), d.StudentService.Replace)
	students.Delete("/:id", middleware.RequireRole("admin"), d.StudentService.Delete)

	api.Get("/courses", middleware.RequireAuth(d.JWT), d.CourseService.List)

	enrollments := api.Group("/enrollments", middleware.RequireAuth(d.JWT))
	enrollments.Post("/", middleware.RequireRole("mahasiswa"), d.EnrollmentService.Create)
	enrollments.Delete("/:id", middleware.RequireRole("mahasiswa"), d.EnrollmentService.Delete)
}
