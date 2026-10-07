package main

import (
	"context"
	"log"
	"time"

	"github.com/joho/godotenv"

	"siakad-mini/app/repository"
	"siakad-mini/app/service"
	"siakad-mini/config"
	"siakad-mini/database"
	"siakad-mini/helper"
)

func main() {
	_ = godotenv.Load()

	logger := config.NewLogger()

	secret := config.GetEnv("JWT_SECRET", "")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET wajib diisi, minimal 32 karakter")
	}

	ctx := context.Background()
	pool, err := database.NewPool(ctx)
	if err != nil {
		log.Fatalf("gagal terhubung ke database: %v", err)
	}
	defer pool.Close()

	accessTTL := time.Duration(config.GetEnvInt("JWT_ACCESS_TTL_MINUTES", 15)) * time.Minute
	jwtManager := helper.NewJWTManager(secret, accessTTL)

	userRepo := repository.NewUserRepository(pool)
	studentRepo := repository.NewStudentRepository(pool)
	courseRepo := repository.NewCourseRepository(pool)
	enrollmentRepo := repository.NewEnrollmentRepository(pool)

	svc := config.Services{
		Auth:       service.NewAuthService(userRepo, studentRepo, jwtManager),
		Student:    service.NewStudentService(studentRepo),
		Course:     service.NewCourseService(courseRepo),
		Enrollment: service.NewEnrollmentService(enrollmentRepo, courseRepo, studentRepo),
	}

	app := config.NewApp(logger, pool, jwtManager, svc)

	port := config.GetEnv("APP_PORT", "3002")
	logger.Info("server_start", "port", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}
