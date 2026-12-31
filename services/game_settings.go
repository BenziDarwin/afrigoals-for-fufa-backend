package services

import (
	"afrigoals.com/internal/football"
	"afrigoals.com/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func matchDefinitions(match models.Match) football.Definitions {
	d := football.DefaultDefinitions()
	s := match.GameSettings.Effective(match.Discipline)
	d.PitchLengthM = s.PitchLengthM
	d.PitchWidthM = s.PitchWidthM
	if match.Discipline == "futsal" {
		d.Version = "afrigoals-futsal-reference-v1"
		d.ProgressiveGainM = 4
		d.LongPassM = 15
		d.ShortPassM = 5
		d.SwitchLateralM = 10
		d.LateralToleranceM = 2
		d.PenaltyAreaRadiusM = 6
		d.GoalHalfWidthM = 1.5
	}
	return d
}

func validateGameLineup(tx *gorm.DB, matchID, clubID uint, starters, bench int, ids []uint) error {
	var match models.Match
	if err := tx.First(&match, matchID).Error; err != nil {
		return err
	}
	if clubID != match.HomeClubID && clubID != match.AwayClubID {
		return fiber.NewError(400, "Team is not part of this match")
	}
	if match.Discipline != "futsal" {
		return nil
	}
	settings := match.GameSettings.Effective(match.Discipline)
	if starters > settings.StartingPlayers || bench > settings.MaximumSubstitutes {
		return fiber.NewError(400, "Lineup exceeds the configured futsal team or bench size")
	}
	seen := map[uint]bool{}
	for _, id := range ids {
		if id == 0 || seen[id] {
			return fiber.NewError(400, "Choose a different player for each squad position")
		}
		seen[id] = true
	}
	if len(ids) == 0 {
		return nil
	}
	var club models.Club
	if err := tx.First(&club, clubID).Error; err != nil {
		return err
	}
	if club.TeamType == "national" {
		return nil
	} // Existing called-up validation follows.
	var count int64
	if err := tx.Model(&models.Player{}).Where("id IN ? AND club_id=?", ids, clubID).Count(&count).Error; err != nil {
		return err
	}
	if int(count) != len(ids) {
		return fiber.NewError(400, "Futsal lineups can include only players in this team's squad")
	}
	return nil
}
