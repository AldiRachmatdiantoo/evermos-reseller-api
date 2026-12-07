package middleware

import (
	"context"
	"net/http"
	"strings"

	"evermos-mini/internal/pkg/jwt"
	"evermos-mini/internal/pkg/response"

	"github.com/gofiber/fiber/v2"
)

const userIDKey = "user_id"

// Auth membaca token dari header `token` (format Postman collection)
// atau `Authorization: Bearer <token>`.
func Auth(jm *jwt.Manager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := c.Get("token")
		if raw == "" {
			raw = c.Get(fiber.HeaderAuthorization)
		}
		raw = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "Bearer "))
		if raw == "" {
			return response.Fail(c, http.StatusUnauthorized, "Unauthorized", "token tidak ditemukan")
		}

		userID, err := jm.Parse(raw)
		if err != nil {
			return response.Fail(c, http.StatusUnauthorized, "Unauthorized", err.Error())
		}
		c.Locals(userIDKey, userID)
		return c.Next()
	}
}

// UserID mengambil id user login yang disimpan middleware Auth.
func UserID(c *fiber.Ctx) uint {
	id, _ := c.Locals(userIDKey).(uint)
	return id
}

type AdminChecker interface {
	IsAdmin(ctx context.Context, userID uint) (bool, error)
}

// AdminOnly harus dipasang setelah Auth. Status admin dicek ke database
// setiap request, jadi perubahan is_admin langsung berlaku tanpa login ulang.
func AdminOnly(checker AdminChecker) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ok, err := checker.IsAdmin(c.UserContext(), UserID(c))
		if err != nil {
			return response.FromError(c, "Forbidden", err)
		}
		if !ok {
			return response.Fail(c, http.StatusForbidden, "Forbidden", "hanya admin yang dapat mengakses")
		}
		return c.Next()
	}
}
