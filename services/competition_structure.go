package services

import (
	"afrigoals.com/database"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"encoding/json"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type competitionFixtureSlot struct {
	ID           uint   `json:"id"`
	SeasonID     uint   `json:"season_id"`
	MatchID      uint   `json:"match_id"`
	Stage        string `json:"stage"`
	GroupName    string `json:"group_name"`
	RoundNumber  int    `json:"round_number"`
	RoundName    string `json:"round_name"`
	BracketSlot  int    `json:"bracket_slot"`
	WinnerClubID *uint  `json:"winner_club_id"`
}

func (competitionFixtureSlot) TableName() string { return "competition_fixture_slots" }
func validCompetitionFormat(s string) bool {
	return s == "league" || s == "knockout" || s == "groups_knockout"
}
func validateFixtureSlot(s competitionFixtureSlot, format string, m models.Match) error {
	if s.RoundNumber < 1 || s.RoundNumber > 128 || s.BracketSlot < 1 || s.BracketSlot > 1024 || len(s.RoundName) > 80 || len(s.GroupName) > 80 {
		return fiber.NewError(400, "Provide a round and position within the allowed range")
	}
	if (format == "league" && s.Stage != "league") || (format == "knockout" && s.Stage != "knockout") || (format == "groups_knockout" && s.Stage != "group" && s.Stage != "knockout") {
		return fiber.NewError(400, "Stage does not match the competition format")
	}
	if s.Stage == "group" && s.GroupName == "" {
		return fiber.NewError(400, "Group name is required")
	}
	if s.Stage != "group" && s.GroupName != "" {
		return fiber.NewError(400, "Only group stages have a group name")
	}
	if s.WinnerClubID != nil && (s.Stage != "knockout" || (*s.WinnerClubID != m.HomeClubID && *s.WinnerClubID != m.AwayClubID) || m.ScoreHome == nil || m.ScoreAway == nil) {
		return fiber.NewError(400, "An advancing team must belong to a completed knockout fixture")
	}
	if s.WinnerClubID != nil && m.ScoreHome != nil && m.ScoreAway != nil && ((*m.ScoreHome > *m.ScoreAway && *s.WinnerClubID != m.HomeClubID) || (*m.ScoreAway > *m.ScoreHome && *s.WinnerClubID != m.AwayClubID)) {
		return fiber.NewError(400, "Advancing team conflicts with the recorded result")
	}

	return nil
}
func SaveCompetitionFixtureSlot(c *fiber.Ctx) error {
	_, season, err := academySeason(c)
	if err != nil {
		return err
	}
	var req competitionFixtureSlot
	if c.BodyParser(&req) != nil {
		return fiber.ErrBadRequest
	}
	req.ID = 0
	req.SeasonID = season.ID
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(season, season.ID).Error; err != nil {
			return err
		}
		var m models.Match
		if err := tx.First(&m, req.MatchID).Error; err != nil {
			return err
		}
		if m.LeagueID == nil || *m.LeagueID != season.LeagueID {
			return fiber.NewError(400, "Fixture belongs to another competition")
		}
		if m.Date.Before(season.StartsOn) || m.Date.After(season.EndsOn.AddDate(0, 0, 1)) {
			return fiber.NewError(400, "Fixture date is outside this season")
		}
		if req.Stage == "group" {
			var count int64
			if err := tx.Table("competition_fixture_slots s").Joins("JOIN matches m ON m.id=s.match_id AND m.deleted_at IS NULL").Where("s.season_id=? AND s.stage='group' AND s.group_name<>? AND s.match_id<>? AND (m.home_club_id IN ? OR m.away_club_id IN ?)", season.ID, req.GroupName, req.MatchID, []uint{m.HomeClubID, m.AwayClubID}, []uint{m.HomeClubID, m.AwayClubID}).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return fiber.NewError(409, "A team is already assigned to another group in this season")
			}
		}
		if err := validateFixtureSlot(req, season.CompetitionFormat, m); err != nil {
			return err
		}
		var existing competitionFixtureSlot
		result := tx.Where("match_id=?", req.MatchID).Find(&existing)
		if result.Error != nil {
			return result.Error
		}
		if existing.ID != 0 && existing.SeasonID != season.ID {
			return fiber.NewError(409, "Fixture is already assigned to another season")
		}
		req.ID = existing.ID
		return tx.Save(&req).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.JSON(req)
}
func PublicCompetitionSeason(c *fiber.Ctx) error {
	id, err := academyID(c, "season_id")
	if err != nil {
		return err
	}
	result, err := publicCompetitionSeasonData(id)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(result)
}
func publicCompetitionSeasonData(id uint) (fiber.Map, error) {
	var season models.CompetitionSeason
	if err := database.DB.First(&season, id).Error; err != nil {
		return nil, academyWriteError(err)
	}
	var league models.League
	if err := database.DB.First(&league, season.LeagueID).Error; err != nil {
		return nil, academyWriteError(err)
	}
	slots := []competitionFixtureSlot{}
	if err := database.DB.Where("season_id=?", id).Order("round_number,bracket_slot").Find(&slots).Error; err != nil {
		return nil, academyWriteError(err)
	}
	fixtures := []models.Match{}
	if err := database.DB.Preload("HomeClub").Preload("AwayClub").Where("id IN (SELECT match_id FROM competition_fixture_slots WHERE season_id=?)", id).Find(&fixtures).Error; err != nil {
		return nil, academyWriteError(err)
	}
	byID := map[uint]models.Match{}
	for _, m := range fixtures {
		byID[m.ID] = m
	}
	groups := map[string][]publicStanding{}
	teams := map[string]map[uint]publicStandingTeam{}
	results := map[string][]publicStandingResult{}
	for _, s := range slots {
		if s.Stage == "knockout" {
			continue
		}
		m, exists := byID[s.MatchID]
		if !exists {
			continue
		}
		key := s.GroupName
		if teams[key] == nil {
			teams[key] = map[uint]publicStandingTeam{}
		}
		teams[key][m.HomeClubID] = publicStandingTeam{ID: m.HomeClubID, Name: m.HomeClub.Name}
		teams[key][m.AwayClubID] = publicStandingTeam{ID: m.AwayClubID, Name: m.AwayClub.Name}
		if m.ScoreHome != nil && m.ScoreAway != nil {
			results[key] = append(results[key], publicStandingResult{HomeID: m.HomeClubID, AwayID: m.AwayClubID, HomeScore: *m.ScoreHome, AwayScore: *m.ScoreAway})
		}
	}
	for key, entries := range teams {
		list := []publicStandingTeam{}
		for _, t := range entries {
			list = append(list, t)
		}
		groups[key] = calculatePublicStandingsWithRules(list, results[key], season.PointsForWin, season.PointsForDraw, season.PointsForLoss, season.BonusWinMargin, season.BonusWinPoints)
	}
	publicFixtures := []publicFixture{}
	if err := publicFixturesQuery(database.DB).Where("m.id IN (SELECT match_id FROM competition_fixture_slots WHERE season_id=?)", id).Order("m.date,m.id").Scan(&publicFixtures).Error; err != nil {
		return nil, academyWriteError(err)
	}
	return fiber.Map{"season": season, "competition": fiber.Map{"id": league.ID, "name": league.Name, "category": league.CompetitionType, "country": league.Country, "discipline": league.Discipline, "game_settings": league.GameSettings.Effective(league.Discipline)}, "slots": slots, "fixtures": publicFixtures, "tables": groups}, nil
}

func PublicCompetitionSeasons(c *fiber.Ctx) error {
	id, err := academyID(c, "league_id")
	if err != nil {
		return err
	}
	seasons := []models.CompetitionSeason{}
	if err := database.DB.Where("league_id=?", id).Order("starts_on DESC,id DESC").Find(&seasons).Error; err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"seasons": seasons})
}
func SetCompetitionFormat(c *fiber.Ctx) error {
	user, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	id, err := academyID(c, "league_id")
	if err != nil {
		return err
	}
	if !middleware.CanManageLeague(user, id) {
		return fiber.ErrForbidden
	}
	var req struct {
		Discipline   *string              `json:"discipline"`
		GameSettings *models.GameSettings `json:"game_settings"`
		Format       string               `json:"competition_format"`
		Category     *string              `json:"competition_type"`
	}
	if c.BodyParser(&req) != nil || !validCompetitionFormat(req.Format) {
		return fiber.NewError(400, "Select league, knockout or groups followed by knockout")
	}
	if req.Category != nil && !competitionType(*req.Category) {
		return fiber.NewError(400, "Select club, academy or international")
	}
	updates := map[string]interface{}{"competition_format": req.Format}
	if req.Category != nil {
		updates["competition_type"] = *req.Category
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var league models.League
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&league, id).Error; err != nil {
			return err
		}
		if req.Discipline != nil {
			if !models.ValidDiscipline(*req.Discipline) {
				return fiber.NewError(400, "Select football or futsal")
			}
			if *req.Discipline != league.Discipline {
				var count int64
				if err := tx.Model(&models.Match{}).Where("league_id=?", id).Count(&count).Error; err != nil {
					return err
				}
				if count > 0 {
					return fiber.NewError(409, "Create a separate competition to change discipline after fixtures exist")
				}
				var linked int64
				if err := tx.Table("club_leagues cl").Joins("JOIN clubs c ON c.id=cl.club_id AND c.deleted_at IS NULL").Where("cl.league_id=? AND c.discipline<>?", id, *req.Discipline).Count(&linked).Error; err != nil {
					return err
				}
				if linked > 0 {
					return fiber.NewError(409, "Remove teams of the other discipline before changing competition discipline")
				}
				league.Discipline = *req.Discipline
				league.GameSettings = models.DefaultGameSettings(league.Discipline)
			}
			updates["discipline"] = league.Discipline
		}
		if req.GameSettings != nil {
			league.GameSettings = *req.GameSettings
		}
		league.GameSettings = league.GameSettings.Effective(league.Discipline)
		if err := league.GameSettings.Validate(); err != nil {
			return fiber.NewError(400, err.Error())
		}
		raw, _ := json.Marshal(league.GameSettings)
		updates["game_settings"] = string(raw)
		if err := tx.Model(&league).Updates(updates).Error; err != nil {
			return err
		}
		return tx.Create(&models.AccessAudit{ActorID: &user.ID, Action: "competition_configuration_updated", ResourceType: "league", ResourceID: id, Purpose: "Manager updated competition category and default format", Outcome: "allowed"}).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"competition_format": req.Format})
}
func GetCompetitionFormat(c *fiber.Ctx) error {
	user, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	id, err := academyID(c, "league_id")
	if err != nil {
		return err
	}
	if !middleware.CanManageLeague(user, id) {
		return fiber.ErrForbidden
	}
	var league models.League
	if err := database.DB.First(&league, id).Error; err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"discipline": league.Discipline, "game_settings": league.GameSettings.Effective(league.Discipline), "competition_format": league.CompetitionFormat, "competition_type": league.CompetitionType})
}

// A competition opens its latest configured season, or its explicitly unassigned legacy fixtures.
func PublicCompetitionOverview(c *fiber.Ctx) error {
	id, err := academyID(c, "league_id")
	if err != nil {
		return err
	}
	var league models.League
	if err := database.DB.First(&league, id).Error; err != nil {
		return academyWriteError(err)
	}
	var latest models.CompetitionSeason
	result := database.DB.Where("league_id=?", id).Order("starts_on DESC,id DESC").Limit(1).Find(&latest)
	if result.Error != nil {
		return academyWriteError(result.Error)
	}
	c.Set("Cache-Control", "no-store")
	if latest.ID != 0 {
		data, err := publicCompetitionSeasonData(latest.ID)
		if err != nil {
			return err
		}
		return c.JSON(data)
	}
	fixtures := []publicFixture{}
	if err := publicFixturesQuery(database.DB).Where("m.league_id=?", id).Order("m.date,m.id").Limit(1000).Scan(&fixtures).Error; err != nil {
		return academyWriteError(err)
	}
	teams := []publicStandingTeam{}
	if err := database.DB.Table("clubs c").Select("c.id,c.name").Where("c.deleted_at IS NULL AND (c.id IN (SELECT club_id FROM club_leagues WHERE league_id=?) OR c.id IN (SELECT home_club_id FROM matches WHERE league_id=? AND deleted_at IS NULL) OR c.id IN (SELECT away_club_id FROM matches WHERE league_id=? AND deleted_at IS NULL))", id, id, id).Scan(&teams).Error; err != nil {
		return academyWriteError(err)
	}
	results := []publicStandingResult{}
	for _, m := range fixtures {
		if m.HomeScore != nil && m.AwayScore != nil {
			results = append(results, publicStandingResult{HomeID: m.HomeID, AwayID: m.AwayID, HomeScore: *m.HomeScore, AwayScore: *m.AwayScore})
		}
	}
	tables := map[string][]publicStanding{}
	if league.CompetitionFormat == "league" {
		tables[""] = calculatePublicStandings(teams, results)
	}
	return c.JSON(fiber.Map{"competition": fiber.Map{"id": league.ID, "name": league.Name, "category": league.CompetitionType, "country": league.Country, "discipline": league.Discipline, "game_settings": league.GameSettings.Effective(league.Discipline)}, "season": fiber.Map{"id": 0, "league_id": id, "name": "Unassigned season", "competition_format": league.CompetitionFormat, "points_for_win": 3, "points_for_draw": 1, "points_for_loss": 0}, "fixtures": fixtures, "slots": []competitionFixtureSlot{}, "tables": tables})
}

func SetSeasonFormat(c *fiber.Ctx) error {
	actor, season, err := academySeason(c)
	if err != nil {
		return err
	}
	var req struct {
		Format string `json:"competition_format"`
	}
	if c.BodyParser(&req) != nil || !validCompetitionFormat(req.Format) {
		return fiber.NewError(400, "Select a valid season format")
	}
	allowed := []string{"league"}
	if req.Format == "knockout" {
		allowed = []string{"knockout"}
	} else if req.Format == "groups_knockout" {
		allowed = []string{"group", "knockout"}
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(season, season.ID).Error; err != nil {
			return err
		}
		var incompatible int64
		if err := tx.Model(&competitionFixtureSlot{}).Where("season_id=? AND stage NOT IN ?", season.ID, allowed).Count(&incompatible).Error; err != nil {
			return err
		}
		if incompatible > 0 {
			return fiber.NewError(409, "Existing fixture stages do not fit this format. Keep the current format or reorganise those fixtures first.")
		}
		if err := tx.Model(season).Update("competition_format", req.Format).Error; err != nil {
			return err
		}
		return tx.Create(&models.AccessAudit{ActorID: &actor.ID, Action: "season_format_updated", ResourceType: "competition_season", ResourceID: season.ID, Purpose: "Manager selected " + req.Format, Outcome: "allowed"}).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"competition_format": req.Format})
}
