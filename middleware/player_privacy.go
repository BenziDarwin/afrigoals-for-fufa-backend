package middleware

import (
	"afrigoals.com/database"
	"afrigoals.com/models"
	"encoding/json"
	"github.com/gofiber/fiber/v2"
	"strings"
)

// Legacy endpoints contain nested player models as well as explicit DTOs. Apply
// the same birth-date policy at the HTTP boundary while those handlers evolve.
// Unknown identities fail closed; record authorisation is always database based.
func ProtectPlayerIdentityResponses() fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		if err != nil {
			return err
		}
		if c.Response().StatusCode() >= 400 || !strings.Contains(string(c.Response().Header.ContentType()), "application/json") {
			return nil
		}
		actor, e := GetUserFromContext(c)
		if e != nil {
			return nil
		}
		if actor.Role == models.AfrigoalsAdmin || c.Locals("authorised_player_import_preview") == true {
			return nil
		}
		var response any
		if json.Unmarshal(c.Response().Body(), &response) != nil {
			return nil
		}
		permissions := map[uint]bool{}
		authorised := func(id uint) bool {
			if allowed, ok := permissions[id]; ok {
				return allowed
			}
			allowed := false
			if id > 0 {
				var player models.Player
				if database.DB.First(&player, id).Error == nil {
					allowed = CanReadPrivatePlayer(actor, &player)
				}
			}
			permissions[id] = allowed
			return allowed
		}
		if redactPlayerIdentity(response, authorised) {
			body, e := json.Marshal(response)
			if e != nil {
				return fiber.ErrInternalServerError
			}
			c.Response().SetBody(body)
			c.Response().Header.Del("ETag")
		}
		return nil
	}
}

func redactPlayerIdentity(value any, authorised func(uint) bool) bool {
	changed := false
	switch item := value.(type) {
	case []any:
		for _, child := range item {
			if redactPlayerIdentity(child, authorised) {
				changed = true
			}
		}
	case map[string]any:
		_, hasDOB := item["date_of_birth"]
		_, legacyDOB := item["DateOfBirth"]
		if hasDOB || legacyDOB {
			var id uint
			for _, key := range []string{"player_id", "ID", "id"} {
				if number, ok := item[key].(float64); ok && number > 0 {
					id = uint(number)
					break
				}
			}
			if !authorised(id) {
				delete(item, "date_of_birth")
				delete(item, "DateOfBirth")
				// Photos are identity data too. Public releases need their own approved
				// projection; raw operational models cannot implicitly publish them.
				delete(item, "photo_url")
				delete(item, "PhotoURL")
				changed = true
			}
		}
		for _, child := range item {
			if redactPlayerIdentity(child, authorised) {
				changed = true
			}
		}
	}
	return changed
}
