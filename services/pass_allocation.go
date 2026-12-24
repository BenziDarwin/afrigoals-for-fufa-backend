package services

import (
	"afrigoals.com/database"
	"afrigoals.com/internal/football"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
)

// AllocatePassParticipants preserves legacy geometry/video gaps and event identity.
// The analyst explicitly chooses the team, passer, actual receiver and outcome.
func AllocatePassParticipants(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	matchID, err := academyID(c, "match_id")
	if err != nil {
		return err
	}
	eventID, err := academyID(c, "id")
	if err != nil {
		return err
	}
	var input struct {
		TeamID         uint   `json:"team_id"`
		PlayerID       uint   `json:"player_id"`
		ReceiverID     *uint  `json:"receiver_player_id"`
		ReceiverTeamID *uint  `json:"receiver_team_id"`
		Outcome        string `json:"outcome"`
		Revision       int    `json:"expected_revision"`
	}
	if c.BodyParser(&input) != nil {
		return fiber.ErrBadRequest
	}
	input.Outcome = strings.ToUpper(input.Outcome)
	if input.TeamID == 0 || input.PlayerID == 0 {
		return fiber.NewError(400, "Select the team and passer")
	}
	if input.Outcome != "SUCCESSFUL" && input.Outcome != "UNSUCCESSFUL" && input.Outcome != "UNKNOWN" {
		return fiber.NewError(400, "Confirm the pass outcome")
	}
	if input.Outcome == "SUCCESSFUL" && input.ReceiverID == nil {
		return fiber.NewError(400, "Select the successful pass receiver")
	}
	if input.ReceiverID != nil && (*input.ReceiverID == 0 || *input.ReceiverID == input.PlayerID) {
		return fiber.NewError(400, "Select a different receiver")
	}
	var event models.AnalysisEvent
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var match models.Match
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&match, matchID).Error; err != nil {
			return err
		}
		if !middleware.CanAnalyseMatch(actor, &match) {
			return fiber.ErrForbidden
		}
		if input.TeamID != match.HomeClubID && input.TeamID != match.AwayClubID {
			return fiber.NewError(400, "Select a team in this match")
		}
		if err := tx.Preload("Participants").Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND match_id=?", eventID, matchID).First(&event).Error; err != nil {
			return err
		}
		if football.CanonicalAction(event.Type) != "pass" {
			return fiber.NewError(400, "This event is not a pass")
		}
		if event.Revision != input.Revision {
			return fiber.NewError(409, "This pass changed. Refresh before allocating it")
		}
		before := event
		event.TeamID = &input.TeamID
		event.PlayerID = &input.PlayerID
		event.SecondaryPlayerID = input.ReceiverID
		event.Outcome = &input.Outcome
		event.Participants = []models.EventParticipant{{PlayerID: input.PlayerID, Role: "ACTOR"}}
		if input.ReceiverID != nil {
			if input.ReceiverTeamID == nil || (*input.ReceiverTeamID != match.HomeClubID && *input.ReceiverTeamID != match.AwayClubID) {
				return fiber.NewError(400, "Select the receiver's match team")
			}
			opponent := *input.ReceiverTeamID != input.TeamID
			if opponent && input.Outcome == "SUCCESSFUL" {
				return fiber.NewError(400, "An opponent receiving control cannot be a successful pass")
			}
			role := "RECEIVER"
			if opponent {
				role = "OPPONENT"
			}
			event.Participants = append(event.Participants, models.EventParticipant{PlayerID: *input.ReceiverID, Role: role})
		}
		if err := validateEventParticipants(tx, &event, match); err != nil {
			return err
		}
		event.Revision++
		event.UpdatedBy = &actor.ID
		if err := tx.Omit(clause.Associations).Model(&event).Updates(map[string]any{"team_id": event.TeamID, "player_id": event.PlayerID, "secondary_player_id": event.SecondaryPlayerID, "player_name": event.PlayerName, "outcome": event.Outcome, "revision": event.Revision, "updated_by": actor.ID}).Error; err != nil {
			return err
		}
		if err := tx.Where("event_id=?", event.ID).Delete(&models.EventParticipant{}).Error; err != nil {
			return err
		}
		for i := range event.Participants {
			event.Participants[i].EventID = event.ID
			if err := tx.Create(&event.Participants[i]).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&models.AnalysisEventStats{}).Where("analysis_event_id=?", event.ID).Updates(map[string]any{"player_id": event.PlayerID, "player_name": event.PlayerName}).Error; err != nil {
			return err
		}
		if err := appendEventRevision(tx, event, &before, actor.ID, "UPDATE", "Analyst confirmed pass allocation"); err != nil {
			return err
		}
		return rebuildEventPhases(tx, matchID)
	})
	if err != nil {
		return captureWriteError(err)
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"event": event}})
}
