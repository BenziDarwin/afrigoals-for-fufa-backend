package services

import (
	"afrigoals.com/database"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"strings"
	"time"
)

// Grants are explicit administrative decisions. Public account preferences never
// reach this handler, and the actor and provenance cannot be supplied by clients.
func CreateRoleGrant(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	if actor.Role != models.AfrigoalsAdmin {
		return fiber.ErrForbidden
	}
	var req struct {
		UserID         uint            `json:"user_id"`
		Role           models.UserRole `json:"role"`
		OrganisationID *uint           `json:"organisation_id"`
		LeagueID       *uint           `json:"league_id"`
		ClubID         *uint           `json:"club_id"`
		MatchID        *uint           `json:"match_id"`
		PersonID       *uint           `json:"person_id"`
		StartsAt       *time.Time      `json:"starts_at"`
		EndsAt         *time.Time      `json:"ends_at"`
		Purpose        string          `json:"purpose"`
	}
	if c.BodyParser(&req) != nil {
		return fiber.ErrBadRequest
	}
	if req.UserID == 0 || !models.IsValidRole(req.Role) || strings.TrimSpace(req.Purpose) == "" || len(req.Purpose) > 240 {
		return fiber.NewError(400, "A valid user, role and administrative purpose are required")
	}
	count := 0
	for _, id := range []*uint{req.OrganisationID, req.LeagueID, req.ClubID, req.MatchID, req.PersonID} {
		if id != nil {
			if *id == 0 {
				return fiber.ErrBadRequest
			}
			count++
		}
	}
	global := req.Role == models.AfrigoalsAdmin || req.Role == models.Fan || req.Role == models.Media || req.Role == models.Scout
	if (global && count != 0) || (!global && count != 1) {
		return fiber.NewError(400, "Select exactly one record scope for this professional role")
	}
	valid := global
	switch req.Role {
	case models.AcademyAdmin:
		valid = req.OrganisationID != nil
	case models.ClubAdmin, models.ClubManager, models.Coach:
		valid = req.ClubID != nil || req.OrganisationID != nil
	case models.LeagueAdmin, models.FUFAAdmin:
		valid = req.LeagueID != nil
	case models.PlayerAccount, models.Guardian, models.Representative, models.RefereeAccount:
		valid = req.PersonID != nil
	case models.DataAnalyst, models.QualityOfficer, models.RefereeAssessor:
		valid = req.MatchID != nil || req.LeagueID != nil
	}
	if !valid {
		return fiber.NewError(400, "The selected scope is not appropriate for this role")
	}
	start := time.Now().UTC()
	if req.StartsAt != nil {
		start = *req.StartsAt
	}
	if req.EndsAt != nil && !req.EndsAt.After(start) {
		return fiber.NewError(400, "The grant must end after it starts")
	}
	grant := models.RoleGrant{UserID: req.UserID, Role: req.Role, OrganisationID: req.OrganisationID, LeagueID: req.LeagueID, ClubID: req.ClubID, MatchID: req.MatchID, PersonID: req.PersonID, StartsAt: start, EndsAt: req.EndsAt, GrantedBy: actor.ID, Source: "administrator"}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var target models.User
		if err := tx.First(&target, req.UserID).Error; err != nil {
			return err
		}
		if err := tx.Create(&grant).Error; err != nil {
			return err
		}
		return tx.Create(&models.AccessAudit{ActorID: &actor.ID, Action: "role_grant_created", ResourceType: "role_grant", ResourceID: grant.ID, Purpose: req.Purpose, Outcome: "allowed"}).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.Status(201).JSON(grant)
}

func RevokeRoleGrant(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	if actor.Role != models.AfrigoalsAdmin {
		return fiber.ErrForbidden
	}
	id, err := academyID(c, "grant_id")
	if err != nil {
		return err
	}
	var req struct {
		Purpose string `json:"purpose"`
	}
	if c.BodyParser(&req) != nil || strings.TrimSpace(req.Purpose) == "" || len(req.Purpose) > 240 {
		return fiber.NewError(400, "An administrative purpose is required")
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var grant models.RoleGrant
		if err := tx.First(&grant, id).Error; err != nil {
			return err
		}
		// Legacy account assignments still have primary-role compatibility paths.
		// Revoking these needs the account reassignment workflow, rather than claiming
		// that revoking a supplementary grant has removed primary access.
		if grant.Source != "administrator" {
			return fiber.NewError(409, "Reassign this account's primary role before revoking its legacy ownership")
		}
		if grant.UserID == actor.ID && grant.Role == models.AfrigoalsAdmin {
			return fiber.NewError(409, "Another administrator must review this change")
		}
		if grant.RevokedAt != nil {
			return nil
		}
		var target models.User
		if err := tx.First(&target, grant.UserID).Error; err != nil {
			return err
		}
		if target.Role == grant.Role && (target.Role == models.ClubManager || target.Role == models.LeagueAdmin || target.Role == models.AfrigoalsAdmin) {
			return fiber.NewError(409, "Reassign this account's primary role before revoking its organisation access")
		}
		if err := tx.Model(&grant).Update("revoked_at", time.Now().UTC()).Error; err != nil {
			return err
		}
		return tx.Create(&models.AccessAudit{ActorID: &actor.ID, Action: "role_grant_revoked", ResourceType: "role_grant", ResourceID: id, Purpose: req.Purpose, Outcome: "allowed"}).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.SendStatus(204)
}

func ListRoleGrants(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	id, err := academyID(c, "user_id")
	if err != nil {
		return err
	}
	if actor.Role != models.AfrigoalsAdmin && actor.ID != id {
		return fiber.ErrForbidden
	}
	grants := []models.RoleGrant{}
	if err := database.DB.Where("user_id=?", id).Order("id DESC").Limit(200).Find(&grants).Error; err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(fiber.Map{"grants": grants})
}
