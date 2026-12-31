package services

import (
	"afrigoals.com/database"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"math"
	"sort"
)

type substitutionPlayer struct {
	PlayerID uint   `json:"player_id"`
	ClubID   uint   `json:"club_id"`
	Name     string `json:"name"`
	Number   int    `json:"jersey_number"`
	Position string `json:"position"`
	Starter  bool   `json:"starter"`
}
type substitutionView struct {
	ID         uint    `json:"id"`
	ClubID     uint    `json:"club_id"`
	PlayerOff  uint    `json:"player_off_id"`
	PlayerOn   uint    `json:"player_on_id"`
	OffName    string  `json:"off_name"`
	OnName     string  `json:"on_name"`
	OffNumber  int     `json:"off_number"`
	OnNumber   int     `json:"on_number"`
	Timestamp  float64 `json:"timestamp_seconds"`
	MatchClock *int    `json:"match_clock_seconds"`
	Period     int     `json:"period"`
	VideoID    *uint   `json:"video_id"`
}

func substitutionRoster(tx *gorm.DB, match models.Match) ([]substitutionPlayer, error) {
	rows := []substitutionPlayer{}
	err := tx.Raw(`SELECT lp.player_id,f.club_id,lp.name,lp.jersey_number AS number,lp.position,true AS starter FROM lineup_players lp JOIN formations f ON f.id=lp.formation_id WHERE f.match_id=? AND f.club_id IN ? AND f.deleted_at IS NULL AND lp.deleted_at IS NULL UNION ALL SELECT sp.player_id,f.club_id,sp.name,sp.jersey_number AS number,sp.position,false AS starter FROM substitutes sp JOIN formations f ON f.id=sp.formation_id WHERE f.match_id=? AND f.club_id IN ? AND f.deleted_at IS NULL AND sp.deleted_at IS NULL`, match.ID, []uint{match.HomeClubID, match.AwayClubID}, match.ID, []uint{match.HomeClubID, match.AwayClubID}).Scan(&rows).Error
	return rows, err
}
func substitutionViews(roster []substitutionPlayer, events []models.AnalysisEvent) []substitutionView {
	byID := map[uint]substitutionPlayer{}
	for _, p := range roster {
		byID[p.PlayerID] = p
	}
	rows := []substitutionView{}
	for _, e := range events {
		if e.Type != "substitution" || e.TeamID == nil || e.PlayerID == nil || e.SecondaryPlayerID == nil {
			continue
		}
		off, okOff := byID[*e.PlayerID]
		on, okOn := byID[*e.SecondaryPlayerID]
		if !okOff || !okOn || off.ClubID != *e.TeamID || on.ClubID != *e.TeamID {
			continue
		}
		rows = append(rows, substitutionView{e.ID, *e.TeamID, *e.PlayerID, *e.SecondaryPlayerID, off.Name, on.Name, off.Number, on.Number, e.TimestampSeconds, e.MatchClockSeconds, e.Period, e.VideoID})
	}
	return rows
}
func validateSubstitutionTimeline(roster []substitutionPlayer, events []models.AnalysisEvent, rolling ...bool) error {
	players := map[uint]substitutionPlayer{}
	active := map[uint]bool{}
	entered := map[uint]bool{}
	dismissed := map[uint]bool{}
	allowReturn := len(rolling) > 0 && rolling[0]
	for _, p := range roster {
		if prior, ok := players[p.PlayerID]; ok && prior.ClubID != p.ClubID {
			return fiber.NewError(409, "A player appears in both match squads. Correct the lineups first")
		}
		players[p.PlayerID] = p
		active[p.PlayerID] = p.Starter
	}
	rows := append([]models.AnalysisEvent{}, events...)
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.VideoID != nil && b.VideoID != nil && *a.VideoID == *b.VideoID {
			if a.TimestampSeconds != b.TimestampSeconds {
				return a.TimestampSeconds < b.TimestampSeconds
			}
		} else if a.MatchClockSeconds != nil && b.MatchClockSeconds != nil {
			if *a.MatchClockSeconds != *b.MatchClockSeconds {
				return *a.MatchClockSeconds < *b.MatchClockSeconds
			}
		}
		return a.ID < b.ID
	})
	for _, e := range rows {
		if e.Type == "red_card" && e.PlayerID != nil {
			active[*e.PlayerID] = false
			dismissed[*e.PlayerID] = true
			entered[*e.PlayerID] = true
			continue
		}
		if e.Type != "substitution" || e.PlayerID == nil || e.SecondaryPlayerID == nil {
			continue
		}
		off, on := *e.PlayerID, *e.SecondaryPlayerID
		a, okA := players[off]
		b, okB := players[on]
		if !okA || !okB || off == on || e.TeamID == nil || a.ClubID != *e.TeamID || b.ClubID != *e.TeamID {
			return fiber.NewError(400, "Choose two different players from the selected match squad")
		}
		if !active[off] {
			return fiber.NewError(409, "The player coming off is not on the pitch at this time")
		}
		if active[on] || dismissed[on] || (!allowReturn && (b.Starter || entered[on])) {
			return fiber.NewError(409, "The player coming on must be eligible and off the pitch")
		}
		active[off] = false
		active[on] = true
		entered[on] = true
	}
	return nil
}
func matchSubstitutionEvents(tx *gorm.DB, id uint) ([]models.AnalysisEvent, error) {
	rows := []models.AnalysisEvent{}
	err := tx.Where("match_id=? AND type IN ?", id, []string{"substitution", "red_card"}).Order("timestamp_seconds,id").Find(&rows).Error
	return rows, err
}
func ListMatchSubstitutions(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	id, err := academyID(c, "match_id")
	if err != nil {
		return err
	}
	var match models.Match
	if err := database.DB.First(&match, id).Error; err != nil {
		return academyWriteError(err)
	}
	if !middleware.CanAnalyseMatch(actor, &match) {
		return fiber.ErrForbidden
	}
	roster, err := substitutionRoster(database.DB, match)
	if err != nil {
		return academyWriteError(err)
	}
	events, err := matchSubstitutionEvents(database.DB, id)
	if err != nil {
		return academyWriteError(err)
	}
	c.Set("Cache-Control", "private, no-store")
	return c.JSON(fiber.Map{"discipline": match.Discipline, "game_settings": match.GameSettings.Effective(match.Discipline), "roster": roster, "substitutions": substitutionViews(roster, events)})
}
func CreateMatchSubstitution(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	id, err := academyID(c, "match_id")
	if err != nil {
		return err
	}
	var req struct {
		ClubID     uint    `json:"club_id"`
		Off        uint    `json:"player_off_id"`
		On         uint    `json:"player_on_id"`
		VideoID    uint    `json:"video_id"`
		Timestamp  float64 `json:"timestamp_seconds"`
		MatchClock *int    `json:"match_clock_seconds"`
		Period     int     `json:"period"`
		ClientID   string  `json:"client_event_id"`
	}
	if c.BodyParser(&req) != nil || req.ClientID == "" {
		return fiber.ErrBadRequest
	}
	if _, err := uuid.Parse(req.ClientID); err != nil {
		return fiber.NewError(400, "Invalid capture identifier")
	}
	if math.IsNaN(req.Timestamp) || math.IsInf(req.Timestamp, 0) || req.Timestamp < 0 || req.Period < 1 || req.Period > 4 || req.MatchClock != nil && (*req.MatchClock < 0 || *req.MatchClock > 14400) {
		return fiber.NewError(400, "Invalid match period or time")
	}
	var event models.AnalysisEvent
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
		existing := tx.Where("match_id=? AND created_by=? AND client_event_id=?", id, actor.ID, req.ClientID).First(&event)
		if existing.Error == nil {
			if event.TimestampSeconds != math.Round(req.Timestamp*1000)/1000 || event.VideoID == nil || *event.VideoID != req.VideoID || event.Period != req.Period || ((event.MatchClockSeconds == nil) != (req.MatchClock == nil)) || (event.MatchClockSeconds != nil && req.MatchClock != nil && *event.MatchClockSeconds != *req.MatchClock) || event.Type != "substitution" || event.PlayerID == nil || *event.PlayerID != req.Off || event.SecondaryPlayerID == nil || *event.SecondaryPlayerID != req.On || event.TeamID == nil || *event.TeamID != req.ClubID {
				return fiber.NewError(409, "Capture identifier already used")
			}
			return nil
		}
		if !errors.Is(existing.Error, gorm.ErrRecordNotFound) {
			return existing.Error
		}
		var video models.Video
		if err := tx.Where("id=? AND match_id=?", req.VideoID, id).First(&video).Error; err != nil {
			return fiber.NewError(400, "Select a video belonging to this match")
		}
		if video.DurationSec != nil && req.Timestamp > float64(*video.DurationSec)+1 {
			return fiber.NewError(400, "Timestamp is beyond the selected video")
		}
		roster, err := substitutionRoster(tx, match)
		if err != nil {
			return err
		}
		rows, err := matchSubstitutionEvents(tx, id)
		if err != nil {
			return err
		}
		for _, e := range rows {
			if e.Type == "substitution" && e.VideoID != nil && *e.VideoID != req.VideoID && (e.MatchClockSeconds == nil || req.MatchClock == nil) {
				return fiber.NewError(409, "Enter the match minute when substitutions span multiple videos")
			}
		}
		teamName := match.HomeClub.Name
		var club models.Club
		if err := tx.First(&club, req.ClubID).Error; err != nil {
			return err
		}
		teamName = club.Name
		notes := "team:" + teamName
		confidence := 1.0
		event = models.AnalysisEvent{ConfidenceScore: &confidence, MatchID: id, VideoID: &req.VideoID, Type: "substitution", TeamID: &req.ClubID, PlayerID: &req.Off, SecondaryPlayerID: &req.On, TimestampSeconds: math.Round(req.Timestamp*1000) / 1000, MatchClockSeconds: req.MatchClock, Period: req.Period, Notes: &notes, CreatedBy: actor.ID, UpdatedBy: &actor.ID, Source: "ANALYST", Revision: 1, ClientEventID: &req.ClientID}
		event.ID = ^uint(0)
		rows = append(rows, event)
		if err := validateSubstitutionTimeline(roster, rows, match.GameSettings.Effective(match.Discipline).RollingSubstitutions); err != nil {
			return err
		}
		event.ID = 0
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		return appendEventRevision(tx, event, nil, actor.ID, "CREATE", "Substitution recorded")
	})
	if err != nil {
		return academyWriteError(err)
	}
	c.Set("Cache-Control", "private, no-store")
	return c.Status(201).JSON(fiber.Map{"event": event})
}
func validateSubstitutionRemoval(tx *gorm.DB, match models.Match, id uint) error {
	roster, err := substitutionRoster(tx, match)
	if err != nil {
		return err
	}
	rows, err := matchSubstitutionEvents(tx, match.ID)
	if err != nil {
		return err
	}
	remaining := []models.AnalysisEvent{}
	for _, e := range rows {
		if e.ID != id {
			remaining = append(remaining, e)
		}
	}
	if err := validateSubstitutionTimeline(roster, remaining, match.GameSettings.Effective(match.Discipline).RollingSubstitutions); err != nil {
		return fiber.NewError(409, "Correct later dependent substitutions before removing this event")
	}
	return nil
}
