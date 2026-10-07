package service

import (
	"github.com/gofiber/fiber/v2"

	"siakad-mini/app/model"
	"siakad-mini/app/repository"
	"siakad-mini/helper"
)

type AuthService struct {
	users    repository.UserRepository
	students repository.StudentRepository
	jwt      *helper.JWTManager
}

func NewAuthService(users repository.UserRepository, students repository.StudentRepository, jwt *helper.JWTManager) *AuthService {
	return &AuthService{users: users, students: students, jwt: jwt}
}

func (s *AuthService) Login(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("Body harus berupa JSON yang valid")
	}
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	user, err := s.users.FindByEmail(ctx, req.Email)
	if err != nil {
		helper.VerifyDummyPassword(req.Password)
		return helper.Unauthorized("Email atau password salah")
	}
	if !helper.VerifyPassword(user.Password, req.Password) {
		return helper.Unauthorized("Email atau password salah")
	}

	if user.Role == "mahasiswa" {
		if _, err := s.students.FindByUserID(ctx, user.ID); err != nil {
			return helper.Unauthorized("Email atau password salah")
		}
	}

	token, err := s.jwt.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return helper.Internal(err)
	}

	return helper.Success(c, fiber.StatusOK, "Login berhasil", model.TokenResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int(s.jwt.AccessTTL().Seconds()),
		User:        model.UserBrief{ID: user.ID, Email: user.Email, Role: user.Role},
	})
}

func (s *AuthService) Me(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	current, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("Belum terautentikasi")
	}

	resp := model.MeResponse{
		UserBrief: model.UserBrief{ID: current.UserID, Email: current.Email, Role: current.Role},
	}

	if current.Role == "mahasiswa" {
		if student, err := s.students.FindByUserID(ctx, current.UserID); err == nil {
			resp.Student = &model.StudentBrief{
				NIM: student.NIM, Nama: student.Nama, Prodi: student.Prodi, Angkatan: student.Angkatan,
			}
		}
	}

	return helper.Success(c, fiber.StatusOK, "Profil berhasil diambil", resp)
}
