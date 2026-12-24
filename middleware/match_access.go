package middleware

import (
	"afrigoals.com/database"
	"afrigoals.com/models"
	"github.com/gofiber/fiber/v2"
	"strconv"
	"strings"
)

// Raw footage, model jobs and corrections require an assigned analyst scope.
// Recipient report handlers apply their additional team/publication policy.
func MatchWorkspaceAccess() fiber.Handler {
	return func(c *fiber.Ctx) error {
		actor, err := GetUserFromContext(c)
		if err != nil {
			return fiber.ErrUnauthorized
		}
		id, err := strconv.ParseUint(c.Params("match_id"), 10, 32)
		if err != nil || id == 0 {
			return fiber.NewError(400, "Invalid match ID")
		}
		var match models.Match
		if err := database.DB.First(&match, id).Error; err != nil {
			return fiber.ErrNotFound
		}
		if CanAnalyseMatch(actor, &match) {
			return c.Next()
		}
		path := strings.TrimPrefix(c.Path(), "/api/v1/analyst-matches/"+c.Params("match_id"))
		recipient := false
		for _, prefix := range []string{"/team-behaviour", "/pass-map", "/pass-network", "/possessions", "/sequences", "/report-review", "/team-reports", "/performance-report", "/team-performance/pdf", "/player-reports", "/ai-assistant"} {
			if path == prefix || strings.HasPrefix(path, prefix+"/") {
				recipient = true
				break
			}
		}
		if c.Method() == fiber.MethodGet && path == "/players" {
			recipient = true
		}
		if recipient && (CanReadClub(actor, match.HomeClubID) || CanReadClub(actor, match.AwayClubID)) {
			return c.Next()
		}
		return fiber.ErrForbidden
	}
}
