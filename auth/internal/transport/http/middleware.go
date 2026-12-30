package http

import (
	"errors"

	"auth-svc/internal/authority"

	"github.com/gofiber/fiber/v3"
)

const (
	localUserID    = "user_id"
	refreshTokenID = "refresh_token_id"
)

func RequireSuperAdmin(service *authority.Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		accessToken, err := bearerToken(c)
		if err != nil {
			return deny(c, fiber.StatusUnauthorized, err.Error())
		}

		claims, err := service.AuthorizeSuperAdmin(c.Context(), accessToken)
		if err != nil {
			if errors.Is(err, authority.ErrForbidden) {
				return deny(c, fiber.StatusForbidden, "super_admin role required")
			}
			return deny(c, fiber.StatusUnauthorized, "invalid or expired token")
		}

		c.Locals(localUserID, claims.UserID)
		return c.Next()
	}
}

func RequireSelf(service *authority.Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		accessToken, err := bearerToken(c)
		if err != nil {
			return deny(c, fiber.StatusUnauthorized, err.Error())
		}

		claims, err := service.Authorize(c.Context(), accessToken)
		if err != nil {
			return deny(c, fiber.StatusUnauthorized, "invalid or expired token")
		}
		if claims.UserID != c.Params("id") {
			return deny(c, fiber.StatusForbidden, "token does not belong to this user")
		}

		c.Locals(localUserID, claims.UserID)
		return c.Next()
	}
}

func deny(c fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{
		"status": false,
		"msg":    msg,
	})
}

func currentUserID(c fiber.Ctx) string {
	id, _ := c.Locals(localUserID).(string)
	return id
}

func currentRefreshTokenID(c fiber.Ctx) string {
	id, _ := c.Locals(refreshTokenID).(string)
	return id
}
