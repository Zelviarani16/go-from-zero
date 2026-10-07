package middleware

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"

	"siakad-mini/helper"
)

func RequireAuth(jwtManager *helper.JWTManager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get(fiber.HeaderAuthorization)
		if !strings.HasPrefix(header, "Bearer ") {
			return helper.Unauthorized("Header Authorization tidak ada atau salah bentuk")
		}
		token := strings.TrimPrefix(header, "Bearer ")

		claims, err := jwtManager.Parse(token)
		if err != nil {
			return helper.Unauthorized("Token tidak ada, salah, atau kedaluwarsa")
		}

		helper.SetCurrentUser(c, helper.AuthUser{
			UserID: claims.UserID, Email: claims.Email, Role: claims.Role,
		})
		return c.Next()
	}
}

func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := helper.CurrentUser(c)
		if !ok {
			return helper.Unauthorized("Belum terautentikasi")
		}
		for _, r := range roles {
			if user.Role == r {
				return c.Next()
			}
		}
		return helper.Forbidden("Role " + user.Role + " tidak berhak mengakses endpoint ini")
	}
}

func LoginRateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        5,
		Expiration: time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return helper.TooManyRequests("Terlalu banyak percobaan login, coba lagi dalam satu menit")
		},
	})
}
