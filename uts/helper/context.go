package helper

import "github.com/gofiber/fiber/v2"

type AuthUser struct {
	UserID int
	Email  string
	Role   string
}

func SetCurrentUser(c *fiber.Ctx, u AuthUser) { c.Locals("auth_user", u) }

func CurrentUser(c *fiber.Ctx) (AuthUser, bool) {
	u, ok := c.Locals("auth_user").(AuthUser)
	return u, ok
}
