package middleware

import (
	"afrigoals.com/models"
	"github.com/gofiber/fiber/v2"
	"strings"
)

// New audience accounts use explicit projections. Legacy directory handlers
// were built for operational users and may preload private associations.
func AudienceAccessBoundary() fiber.Handler {
	return func(c *fiber.Ctx) error {
		actor, err := GetUserFromContext(c)
		if err != nil {
			return fiber.ErrUnauthorized
		}
		switch actor.Role {
		case models.Fan, models.Media, models.Coach:
		default:
			return c.Next()
		}
		path := c.Path()
		if strings.HasPrefix(path, "/api/v1/auth/") || strings.HasPrefix(path, "/api/v1/dashboards/") || strings.HasPrefix(path, "/api/v1/media/") || path == "/api/v1/my/access-requests" {
			return c.Next()
		}
		if c.Method() == fiber.MethodGet && strings.HasPrefix(path, "/api/v1/users/") && strings.HasSuffix(path, "/role-grants") {
			return c.Next()
		}
		if actor.Role == models.Coach && strings.HasPrefix(path, "/api/v1/analyst-matches/") {
			return c.Next()
		}
		return fiber.ErrForbidden
	}
}
