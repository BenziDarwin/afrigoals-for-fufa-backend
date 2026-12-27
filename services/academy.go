package services

import (
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"afrigoals.com/database"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func academyWriteError(err error) error {
	var httpError *fiber.Error
	if errors.As(err, &httpError) {
		return err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.ErrNotFound
	}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "42P01", "42703":
			return fiber.NewError(503, "Database upgrade required. Apply the pending API migrations before using academy features.")
		case "23505":
			return fiber.NewError(409, "This registration or configuration already exists")
		case "23503", "23514":
			return fiber.NewError(400, "The selected records or configuration are inconsistent")
		}
	}
	return fiber.NewError(500, "Could not load or update academy records")
}

func academyID(c *fiber.Ctx, name string) (uint, error) {
	value, err := strconv.ParseUint(c.Params(name), 10, 32)
	if err != nil || value == 0 {
		return 0, fiber.NewError(400, "Invalid "+name)
	}
	return uint(value), nil
}

func academyName(value string) bool {
	return strings.TrimSpace(value) != "" && len(value) <= 160
}

func academyTeamResponse(team models.Club) fiber.Map {
	return fiber.Map{"id": team.ID, "uuid": team.UUID, "name": team.Name, "team_type": team.TeamType, "country_code": team.CountryCode, "organisation_id": team.OrganisationID}
}

func academySeason(c *fiber.Ctx) (*models.User, *models.CompetitionSeason, error) {
	user, err := middleware.GetUserFromContext(c)
	if err != nil {
		return nil, nil, fiber.ErrUnauthorized
	}
	id, err := academyID(c, "season_id")
	if err != nil {
		return nil, nil, err
	}
	var season models.CompetitionSeason
	if err := database.DB.First(&season, id).Error; err != nil {
		return nil, nil, academyWriteError(err)
	}
	if !middleware.CanManageLeague(user, season.LeagueID) {
		return nil, nil, fiber.ErrForbidden
	}
	c.Set("Cache-Control", "private, no-store")
	return user, &season, nil
}

func ListOrganisations(c *fiber.Ctx) error {
	user, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	items := []models.Organisation{}
	query := database.DB.Order("name,id")
	if user.Role != models.AfrigoalsAdmin {
		now := time.Now().UTC()
		query = query.Where("id IN (SELECT organisation_id FROM role_grants WHERE user_id=? AND role IN ? AND revoked_at IS NULL AND starts_at<=? AND (ends_at IS NULL OR ends_at>?) AND organisation_id IS NOT NULL)", user.ID, []models.UserRole{models.AcademyAdmin, models.ClubAdmin}, now, now)
	}
	if kind := c.Query("kind"); kind != "" {
		query = query.Where("kind=?", kind)
	}
	if err := query.Limit(200).Find(&items).Error; err != nil {
		return academyWriteError(err)
	}
	c.Set("Cache-Control", "private, no-store")
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"organisations": items}})
}

func CreateOrganisation(c *fiber.Ctx) error {
	user, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	var req struct {
		Name        string `json:"name"`
		Kind        string `json:"kind"`
		CountryCode string `json:"country_code"`
		LogoURL     string `json:"logo_url"`
	}
	if c.BodyParser(&req) != nil || !academyName(req.Name) {
		return fiber.NewError(400, "Provide an organisation name of at most 160 characters")
	}
	if req.Kind != "academy" && req.Kind != "club" && req.Kind != "school" && req.Kind != "institution" {
		return fiber.NewError(400, "Select an organisation type")
	}
	if req.LogoURL != "" {
		parsed, err := url.Parse(req.LogoURL)
		if err != nil || parsed.Host == "" || parsed.Scheme != "https" {
			return fiber.NewError(400, "Logo must use a valid HTTPS URL")
		}
	}
	item := models.Organisation{Name: strings.TrimSpace(req.Name), Kind: req.Kind, CountryCode: strings.ToUpper(strings.TrimSpace(req.CountryCode)), LogoURL: req.LogoURL, CreatedBy: user.ID}
	if err := database.DB.Create(&item).Error; err != nil {
		return academyWriteError(err)
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": fiber.Map{"organisation": item}})
}

func ListOrganisationTeams(c *fiber.Ctx) error {
	id, err := academyID(c, "organisation_id")
	if err != nil {
		return err
	}
	if err := requireOrganisationManager(c, id); err != nil {
		return err
	}
	var organisation models.Organisation
	if err := database.DB.First(&organisation, id).Error; err != nil {
		return academyWriteError(err)
	}
	teams := []models.Club{}
	if err := database.DB.Where("organisation_id=?", id).Order("name,id").Find(&teams).Error; err != nil {
		return academyWriteError(err)
	}
	c.Set("Cache-Control", "private, no-store")
	items := make([]fiber.Map, 0, len(teams))
	for _, team := range teams {
		items = append(items, academyTeamResponse(team))
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"teams": items}})
}

func CreateOrganisationTeam(c *fiber.Ctx) error {
	id, err := academyID(c, "organisation_id")
	if err != nil {
		return err
	}
	if err := requireOrganisationManager(c, id); err != nil {
		return err
	}
	var req struct {
		Name string `json:"name"`
	}
	if c.BodyParser(&req) != nil || !academyName(req.Name) {
		return fiber.NewError(400, "Provide a team name of at most 160 characters")
	}
	var organisation models.Organisation
	if err := database.DB.First(&organisation, id).Error; err != nil {
		return academyWriteError(err)
	}
	var country models.Country
	if err := database.DB.Where("code=?", organisation.CountryCode).First(&country).Error; err != nil {
		return academyWriteError(err)
	}
	team := models.Club{Name: strings.TrimSpace(req.Name), TeamType: "club", Country: country.Name, CountryCode: &organisation.CountryCode, OrganisationID: &id}
	if err := database.DB.Create(&team).Error; err != nil {
		return academyWriteError(err)
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": fiber.Map{"team": academyTeamResponse(team)}})
}

func requireOrganisationManager(c *fiber.Ctx, id uint) error {
	user, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	if user.Role == models.AfrigoalsAdmin || middleware.HasScopedRole(user, []models.UserRole{models.AcademyAdmin, models.ClubAdmin}, middleware.RecordScope{OrganisationID: id}) {
		return nil
	}
	return fiber.ErrForbidden
}

func LinkOrganisationTeam(c *fiber.Ctx) error {
	organisationID, err := academyID(c, "organisation_id")
	if err != nil {
		return err
	}
	clubID, err := academyID(c, "club_id")
	if err != nil {
		return err
	}
	var team models.Club
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var organisation models.Organisation
		if err := tx.First(&organisation, organisationID).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&team, clubID).Error; err != nil {
			return err
		}
		if team.OrganisationID != nil && *team.OrganisationID != organisationID {
			return fiber.NewError(409, "The team already belongs to another organisation")
		}
		return tx.Model(&team).Update("organisation_id", organisationID).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"team": academyTeamResponse(team)}})
}

func ListCompetitionSeasons(c *fiber.Ctx) error {
	user, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	leagueID, err := academyID(c, "league_id")
	if err != nil {
		return err
	}
	if !middleware.CanManageLeague(user, leagueID) {
		return fiber.ErrForbidden
	}
	items := []models.CompetitionSeason{}
	if err := database.DB.Where("league_id=?", leagueID).Order("starts_on DESC,id DESC").Find(&items).Error; err != nil {
		return academyWriteError(err)
	}
	c.Set("Cache-Control", "private, no-store")
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"seasons": items}})
}

func CreateCompetitionSeason(c *fiber.Ctx) error {
	user, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	leagueID, err := academyID(c, "league_id")
	if err != nil {
		return err
	}
	if !middleware.CanManageLeague(user, leagueID) {
		return fiber.ErrForbidden
	}
	var req struct {
		CompetitionFormat string `json:"competition_format"`
		Name              string `json:"name"`
		StartsOn          string `json:"starts_on"`
		EndsOn            string `json:"ends_on"`
	}
	if c.BodyParser(&req) != nil || !academyName(req.Name) {
		return fiber.NewError(400, "Provide a season name of at most 160 characters")
	}
	start, err := time.Parse("2006-01-02", req.StartsOn)
	if err != nil {
		return fiber.NewError(400, "Season dates must use YYYY-MM-DD")
	}
	end, err := time.Parse("2006-01-02", req.EndsOn)
	if err != nil || end.Before(start) {
		return fiber.NewError(400, "Season end must be on or after its start")
	}
	var league models.League
	if err := database.DB.First(&league, leagueID).Error; err != nil {
		return academyWriteError(err)
	}
	if req.CompetitionFormat == "" {
		req.CompetitionFormat = league.CompetitionFormat
	}
	if !validCompetitionFormat(req.CompetitionFormat) {
		return fiber.NewError(400, "Invalid competition format")
	}
	item := models.CompetitionSeason{CompetitionFormat: req.CompetitionFormat, LeagueID: leagueID, Name: strings.TrimSpace(req.Name), StartsOn: start, EndsOn: end, CreatedBy: user.ID}
	if err := database.DB.Create(&item).Error; err != nil {
		return academyWriteError(err)
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": fiber.Map{"season": item}})
}

func GetSeasonConfiguration(c *fiber.Ctx) error {
	_, season, err := academySeason(c)
	if err != nil {
		return err
	}
	categories := []models.AgeCategory{}
	rules := []models.CompetitionRule{}
	entries := []models.CompetitionEntry{}
	if err := database.DB.Where("season_id=?", season.ID).Order("id").Find(&categories).Error; err != nil {
		return academyWriteError(err)
	}
	if err := database.DB.Where("season_id=?", season.ID).Order("id").Find(&rules).Error; err != nil {
		return academyWriteError(err)
	}
	if err := database.DB.Where("season_id=?", season.ID).Preload("Club").Order("id").Find(&entries).Error; err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"season": season, "categories": categories, "rules": rules, "entries": entries}})
}

func CreateAgeCategory(c *fiber.Ctx) error {
	_, season, err := academySeason(c)
	if err != nil {
		return err
	}
	var req struct {
		Name            string `json:"name"`
		MinimumAge      *int   `json:"minimum_age"`
		MaximumAge      *int   `json:"maximum_age"`
		EligibilityDate string `json:"eligibility_date"`
	}
	if c.BodyParser(&req) != nil || !academyName(req.Name) {
		return fiber.NewError(400, "Provide an age-category name of at most 160 characters")
	}
	if req.MinimumAge != nil && *req.MinimumAge < 0 || req.MaximumAge != nil && *req.MaximumAge < 0 {
		return fiber.NewError(400, "Age bounds cannot be negative")
	}
	if req.MinimumAge != nil && req.MaximumAge != nil && *req.MinimumAge > *req.MaximumAge {
		return fiber.NewError(400, "Minimum age exceeds maximum age")
	}
	var eligibility *time.Time
	if req.EligibilityDate != "" {
		parsed, err := time.Parse("2006-01-02", req.EligibilityDate)
		if err != nil {
			return fiber.NewError(400, "Eligibility date must use YYYY-MM-DD")
		}
		eligibility = &parsed
	}
	if (req.MinimumAge != nil || req.MaximumAge != nil) && eligibility == nil {
		return fiber.NewError(400, "Choose the date used to assess age eligibility")
	}
	item := models.AgeCategory{SeasonID: season.ID, Name: strings.TrimSpace(req.Name), MinimumAge: req.MinimumAge, MaximumAge: req.MaximumAge, EligibilityDate: eligibility}
	if err := database.DB.Create(&item).Error; err != nil {
		return academyWriteError(err)
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": fiber.Map{"category": item}})
}

func CreateCompetitionRule(c *fiber.Ctx) error {
	user, season, err := academySeason(c)
	if err != nil {
		return err
	}
	var req struct {
		AgeCategoryID        uint            `json:"age_category_id"`
		Name                 string          `json:"name"`
		DurationMinutes      int             `json:"duration_minutes"`
		StartingPlayers      int             `json:"starting_players"`
		MaximumSquadSize     int             `json:"maximum_squad_size"`
		MaximumSubstitutions json.RawMessage `json:"maximum_substitutions"`
		PointsForWin         *int            `json:"points_for_win"`
		PointsForDraw        *int            `json:"points_for_draw"`
		PointsForLoss        *int            `json:"points_for_loss"`
	}
	if c.BodyParser(&req) != nil || !academyName(req.Name) || req.AgeCategoryID == 0 {
		return fiber.NewError(400, "Provide a rule name and age category")
	}
	if req.DurationMinutes <= 0 || req.StartingPlayers <= 0 || req.MaximumSquadSize < req.StartingPlayers {
		return fiber.NewError(400, "Choose a positive match duration and starting team size within the squad limit")
	}
	var substitutionLimit *int
	if len(req.MaximumSubstitutions) == 0 || json.Unmarshal(req.MaximumSubstitutions, &substitutionLimit) != nil {
		return fiber.NewError(400, "Specify a substitution limit or null for unlimited")
	}
	if substitutionLimit != nil && *substitutionLimit < 0 {
		return fiber.NewError(400, "Substitution limit cannot be negative")
	}
	if req.PointsForWin == nil || req.PointsForDraw == nil || req.PointsForLoss == nil {
		return fiber.NewError(400, "Specify points for a win, draw and loss")
	}
	if *req.PointsForWin < 0 || *req.PointsForDraw < 0 || *req.PointsForLoss < 0 {
		return fiber.NewError(400, "Points cannot be negative")
	}
	item := models.CompetitionRule{SeasonID: season.ID, AgeCategoryID: req.AgeCategoryID, Name: strings.TrimSpace(req.Name), DurationMinutes: req.DurationMinutes, StartingPlayers: req.StartingPlayers, MaximumSquadSize: req.MaximumSquadSize, MaximumSubstitutions: substitutionLimit, PointsForWin: *req.PointsForWin, PointsForDraw: *req.PointsForDraw, PointsForLoss: *req.PointsForLoss, CreatedBy: user.ID}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var category models.AgeCategory
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND season_id=?", req.AgeCategoryID, season.ID).First(&category).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.CompetitionRule{}).Where("age_category_id=? AND season_id=?", category.ID, season.ID).Select("COALESCE(MAX(version),0)+1").Scan(&item.Version).Error; err != nil {
			return err
		}
		return tx.Create(&item).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": fiber.Map{"rule": item}})
}

func CreateCompetitionEntry(c *fiber.Ctx) error {
	user, season, err := academySeason(c)
	if err != nil {
		return err
	}
	var req struct {
		ClubID        uint `json:"club_id"`
		AgeCategoryID uint `json:"age_category_id"`
		RuleID        uint `json:"rule_id"`
	}
	if c.BodyParser(&req) != nil || req.ClubID == 0 || req.AgeCategoryID == 0 || req.RuleID == 0 {
		return fiber.NewError(400, "Select a team, age category and rule version")
	}
	item := models.CompetitionEntry{SeasonID: season.ID, ClubID: req.ClubID, AgeCategoryID: req.AgeCategoryID, RuleID: req.RuleID, CreatedBy: user.ID}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var league models.League
		if err := tx.First(&league, season.LeagueID).Error; err != nil {
			return err
		}
		var team models.Club
		if err := tx.First(&team, req.ClubID).Error; err != nil {
			return err
		}
		if user.Role != models.AfrigoalsAdmin && !middleware.CanManageClub(user, team.ID) {
			return fiber.ErrForbidden
		}
		var eligible int64
		if err := registrationTeamQuery(tx, league).Where("c.id=?", team.ID).Count(&eligible).Error; err != nil {
			return err
		}
		if eligible == 0 {
			return fiber.NewError(400, "The team does not match this competition category")
		}
		if err := tx.Create(&item).Error; err != nil {
			return err
		}
		return tx.Exec("INSERT INTO club_leagues(club_id,league_id) VALUES (?,?) ON CONFLICT DO NOTHING", team.ID, season.LeagueID).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": fiber.Map{"entry": item}})
}
