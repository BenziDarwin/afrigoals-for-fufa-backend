package services

import (
	"afrigoals.com/database"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func SetMatchCaptain(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	id, err := academyID(c, "match_id")
	if err != nil {
		return err
	}
	var req struct {
		ClubID   uint  `json:"club_id"`
		PlayerID *uint `json:"player_id"`
	}
	if c.BodyParser(&req) != nil {
		return fiber.ErrBadRequest
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var match models.Match
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&match, id).Error; err != nil {
			return err
		}
		if !middleware.CanAnalyseMatch(actor, &match) {
			return fiber.ErrForbidden
		}
		if req.ClubID != match.HomeClubID && req.ClubID != match.AwayClubID {
			return fiber.ErrBadRequest
		}
		var formation models.Formation
		if err := tx.Where("match_id=? AND club_id=?", id, req.ClubID).Order("id DESC").First(&formation).Error; err != nil {
			return err
		}
		if req.PlayerID != nil {
			var n int64
			if err := tx.Model(&models.LineupPlayer{}).Where("formation_id=? AND player_id=?", formation.ID, *req.PlayerID).Count(&n).Error; err != nil {
				return err
			}
			if n != 1 {
				return fiber.NewError(400, "Select a player in the starting XI")
			}
		}
		return tx.Model(&formation).Update("captain_player_id", req.PlayerID).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"saved": true})
}
