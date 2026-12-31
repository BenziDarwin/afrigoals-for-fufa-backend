package services

import (
	"afrigoals.com/database"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"errors"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"net/mail"
	"strings"
	"time"
)

type registrationRequest struct {
	Email           string          `json:"email"`
	FullName        string          `json:"full_name"`
	Password        string          `json:"password"`
	Role            models.UserRole `json:"role"`
	LeagueID        *uint           `json:"league_id"`
	ClubID          *uint           `json:"club_id"`
	OrganisationID  *uint           `json:"organisation_id"`
	Discipline      string          `json:"discipline"`
	CompetitionType string          `json:"competition_type"`
	Country         string          `json:"country"`
}

func competitionType(value string) bool {
	return value == "club" || value == "international" || value == "academy"
}

func registrationTeamQuery(tx *gorm.DB, league models.League) *gorm.DB {
	query := tx.Table("clubs c").Where("c.deleted_at IS NULL AND NOT c.is_external AND c.discipline=?", league.Discipline)
	if league.CompetitionType == "international" {
		return query.Where("c.team_type='national'")
	}
	query = query.Where("c.team_type='club'")
	if league.CompetitionType == "academy" {
		query = query.Where("c.organisation_id IN (SELECT id FROM organisations WHERE kind='academy')")
	}
	return query
}
func professionalSignup(role models.UserRole) bool {
	switch role {
	case models.LeagueAdmin, models.ClubManager, models.Coach, models.AcademyAdmin, models.DataAnalyst:
		return true
	}
	return false
}

func registerCatalogAccount(db *gorm.DB, req registrationRequest) (*models.User, error) {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.FullName = strings.TrimSpace(req.FullName)
	address, err := mail.ParseAddress(req.Email)
	if err != nil || address.Address != req.Email || len(req.Email) > 254 {
		return nil, fiber.NewError(400, "Provide a valid email address")
	}
	if !academyName(req.FullName) || len(req.Password) < 8 || len(req.Password) > 72 {
		return nil, fiber.NewError(400, "Full name and a password of 8–72 bytes are required")
	}
	if !models.IsValidRole(req.Role) {
		return nil, fiber.NewError(400, "Invalid role")
	}
	if !models.IsSelfRegisterable(req.Role) {
		return nil, fiber.ErrForbidden
	}
	professional := professionalSignup(req.Role)
	if !professional && req.Role != models.Fan && req.Role != models.Media && req.Role != models.Scout {
		return nil, fiber.NewError(400, "This role requires registration by an administrator")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fiber.ErrInternalServerError
	}
	user := models.User{Email: req.Email, FullName: req.FullName, Password: string(hashed), Role: req.Role}
	err = db.Transaction(func(tx *gorm.DB) error {
		if professional {
			if err := validateRegistrationScope(tx, req); err != nil {
				return err
			}
			user.Role = models.Fan
			user.RequestedRole = req.Role
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		if professional {
			request := models.AccountAccessRequest{UserID: user.ID, Role: req.Role, LeagueID: *req.LeagueID, ClubID: req.ClubID, OrganisationID: req.OrganisationID, Status: "pending"}
			if err := tx.Create(&request).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, academyWriteError(err)
	}
	return &user, nil
}

func validateRegistrationScope(tx *gorm.DB, req registrationRequest) error {
	if req.LeagueID == nil || *req.LeagueID == 0 || !competitionType(req.CompetitionType) {
		return fiber.NewError(400, "Select an admin-listed competition and its category")
	}
	var league models.League
	if err := tx.Where("id=? AND signup_enabled=true AND competition_type=?", *req.LeagueID, req.CompetitionType).First(&league).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(400, "The selected competition is not open for registration in this category")
		}
		return err
	}
	if req.Country != "" && !strings.EqualFold(strings.TrimSpace(req.Country), league.Country) {
		return fiber.NewError(400, "Selected competition does not belong to the chosen country")
	}
	if req.Discipline != "" && (!models.ValidDiscipline(req.Discipline) || req.Discipline != league.Discipline) {
		return fiber.NewError(400, "Selected competition does not match the playing discipline")
	}
	switch req.Role {
	case models.LeagueAdmin, models.DataAnalyst:
		if req.ClubID != nil || req.OrganisationID != nil {
			return fiber.NewError(400, "Select a competition scope for this role")
		}
	case models.ClubManager, models.Coach:
		if req.ClubID == nil || *req.ClubID == 0 || req.OrganisationID != nil {
			return fiber.NewError(400, "Select an existing team in this competition")
		}
		var count int64
		if err := registrationTeamQuery(tx, league).Joins("JOIN club_leagues cl ON cl.club_id=c.id").Where("c.id=? AND cl.league_id=?", *req.ClubID, *req.LeagueID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return fiber.NewError(400, "The selected team does not belong to this competition")
		}
	case models.AcademyAdmin:
		if req.CompetitionType != "academy" || req.OrganisationID == nil || *req.OrganisationID == 0 || req.ClubID != nil {
			return fiber.NewError(400, "Select an academy registered in the academy competition")
		}
		var count int64
		if err := tx.Table("organisations o").Joins("JOIN clubs c ON c.organisation_id=o.id AND c.deleted_at IS NULL").Joins("JOIN club_leagues cl ON cl.club_id=c.id").Where("o.id=? AND o.kind='academy' AND cl.league_id=?", *req.OrganisationID, *req.LeagueID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return fiber.NewError(400, "The selected academy has no squad in this competition")
		}
	default:
		return fiber.ErrBadRequest
	}
	return nil
}

func RegistrationCatalog(c *fiber.Ctx) error {
	type competition struct {
		GameSettings      models.GameSettings `gorm:"serializer:json" json:"game_settings"`
		CompetitionFormat string              `json:"competition_format"`
		Discipline        string              `json:"discipline"`
		ID                uint                `json:"id"`
		Name              string              `json:"name"`
		Country           string              `json:"country"`
		CountryCode       *string             `json:"country_code"`
		CompetitionType   string              `json:"competition_type"`
	}
	items := []competition{}
	query := database.DB.Model(&models.League{}).Where("signup_enabled=true")
	if country := strings.TrimSpace(c.Query("country")); country != "" {
		query = query.Where("LOWER(country)=LOWER(?)", country)
	}
	if discipline := c.Query("discipline"); discipline != "" {
		if !models.ValidDiscipline(discipline) {
			return fiber.ErrBadRequest
		}
		query = query.Where("discipline=?", discipline)
	}
	if category := c.Query("competition_type"); category != "" {
		if !competitionType(category) {
			return fiber.ErrBadRequest
		}
		query = query.Where("competition_type=?", category)
	}
	if err := query.Select("id,name,country,country_code,discipline,game_settings,competition_format,competition_type").Order("name,id").Limit(500).Find(&items).Error; err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"competitions": items})
}

func RegistrationTeams(c *fiber.Ctx) error {
	id, err := academyID(c, "league_id")
	if err != nil {
		return err
	}
	var league models.League
	if database.DB.Where("id=? AND signup_enabled=true", id).First(&league).Error != nil {
		return fiber.ErrNotFound
	}
	teams := []struct {
		ID             uint   `json:"id"`
		Name           string `json:"name"`
		OrganisationID *uint  `json:"organisation_id"`
	}{}
	if err := registrationTeamQuery(database.DB, league).Select("c.id,c.name,c.organisation_id").Joins("JOIN club_leagues cl ON cl.club_id=c.id").Where("cl.league_id=?", id).Order("c.name,c.id").Limit(1000).Scan(&teams).Error; err != nil {
		return academyWriteError(err)
	}
	academies := []struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}{}
	if err := database.DB.Table("organisations o").Select("DISTINCT o.id,o.name").Joins("JOIN clubs c ON c.organisation_id=o.id AND c.deleted_at IS NULL").Joins("JOIN club_leagues cl ON cl.club_id=c.id").Where("cl.league_id=? AND o.kind='academy'", id).Order("o.name,o.id").Limit(500).Scan(&academies).Error; err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"teams": teams, "academies": academies})
}

func AdminCompetitionCatalog(c *fiber.Ctx) error {
	items := []struct {
		ID                uint                `json:"id"`
		Name              string              `json:"name"`
		Country           string              `json:"country"`
		CountryCode       *string             `json:"country_code"`
		Discipline        string              `json:"discipline"`
		GameSettings      models.GameSettings `gorm:"serializer:json" json:"game_settings"`
		CompetitionFormat string              `json:"competition_format"`
		CompetitionType   string              `json:"competition_type"`
		SignupEnabled     bool                `json:"signup_enabled"`
		Description       string              `json:"description"`
	}{}
	if err := database.DB.Model(&models.League{}).Select("id,name,country,country_code,discipline,game_settings,competition_type,competition_format,signup_enabled,description").Order("name,id").Limit(500).Find(&items).Error; err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"competitions": items})
}

func SaveCompetitionCatalog(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	if actor.Role != models.AfrigoalsAdmin {
		return fiber.ErrForbidden
	}
	var req struct {
		Name              string `json:"name"`
		CountryCode       string `json:"country_code"`
		Discipline        string `json:"discipline"`
		CompetitionFormat string `json:"competition_format"`
		CompetitionType   string `json:"competition_type"`
		SignupEnabled     bool   `json:"signup_enabled"`
		Description       string `json:"description"`
	}
	if c.BodyParser(&req) != nil || !academyName(req.Name) || !competitionType(req.CompetitionType) || len(req.Description) > 2000 {
		return fiber.NewError(400, "Name, directory country and competition category are required")
	}
	if req.CompetitionFormat == "" {
		req.CompetitionFormat = "league"
	}
	if req.CompetitionFormat != "league" && req.CompetitionFormat != "knockout" && req.CompetitionFormat != "groups_knockout" {
		return fiber.NewError(400, "Select league, knockout or groups followed by knockout")
	}
	var country models.Country
	if database.DB.First(&country, "code=?", req.CountryCode).Error != nil {
		return fiber.NewError(400, "Select a country from the directory")
	}
	var league models.League
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if value := c.Params("league_id"); value != "" {
			id, e := academyID(c, "league_id")
			if e != nil {
				return e
			}
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&league, id).Error; err != nil {
				return err
			}
		}
		if league.ID == 0 {
			if req.Discipline == "" {
				req.Discipline = "football"
			}
			if !models.ValidDiscipline(req.Discipline) {
				return fiber.NewError(400, "Select football or futsal")
			}
			league.Discipline = req.Discipline
			league.GameSettings = models.DefaultGameSettings(req.Discipline)
		} else if req.Discipline != "" && req.Discipline != league.Discipline {
			return fiber.NewError(409, "Change discipline through competition settings before adding fixtures")
		}
		league.Name = strings.TrimSpace(req.Name)
		league.Country = country.Name
		league.CountryCode = &country.Code
		league.Description = req.Description
		league.CompetitionType = req.CompetitionType
		league.CompetitionFormat = req.CompetitionFormat
		league.SignupEnabled = req.SignupEnabled
		if err := tx.Save(&league).Error; err != nil {
			return err
		}
		return tx.Create(&models.AccessAudit{ActorID: &actor.ID, Action: "competition_catalog_updated", ResourceType: "league", ResourceID: league.ID, Purpose: "Admin registration catalogue", Outcome: "allowed"}).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"competition": league})
}

func ListAccountAccessRequests(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	rows := []struct {
		models.AccountAccessRequest
		Name             string  `json:"name"`
		Email            string  `json:"email"`
		CompetitionName  string  `json:"competition_name"`
		TeamName         *string `json:"team_name"`
		OrganisationName *string `json:"organisation_name"`
	}{}
	query := database.DB.Table("account_access_requests r").Select("r.*,u.full_name AS name,u.email,l.name AS competition_name,c.name AS team_name,o.name AS organisation_name").Joins("JOIN users u ON u.id=r.user_id AND u.deleted_at IS NULL").Joins("JOIN leagues l ON l.id=r.league_id").Joins("LEFT JOIN clubs c ON c.id=r.club_id").Joins("LEFT JOIN organisations o ON o.id=r.organisation_id")
	if strings.Contains(c.Path(), "/league/access-requests") {
		if actor.Role != models.LeagueAdmin || actor.LeagueID == nil {
			return fiber.ErrForbidden
		}
		query = query.Where("r.league_id=? AND r.role IN ?", *actor.LeagueID, []models.UserRole{models.ClubManager, models.Coach, models.DataAnalyst})
	} else if actor.Role != models.AfrigoalsAdmin {
		query = query.Where("r.user_id=?", actor.ID)
	}
	if err := query.Order("r.created_at DESC,r.id DESC").Limit(200).Scan(&rows).Error; err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"requests": rows})
}

func ReviewAccountAccessRequest(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	if actor.Role != models.AfrigoalsAdmin && actor.Role != models.LeagueAdmin {
		return fiber.ErrForbidden
	}
	id, err := academyID(c, "request_id")
	if err != nil {
		return err
	}
	var req struct {
		Decision string `json:"decision"`
		Notes    string `json:"notes"`
	}
	if c.BodyParser(&req) != nil || (req.Decision != "approved" && req.Decision != "rejected") || strings.TrimSpace(req.Notes) == "" || len(req.Notes) > 1000 {
		return fiber.NewError(400, "An approve/reject decision and review notes are required")
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var request models.AccountAccessRequest
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&request, id).Error; err != nil {
			return err
		}
		if actor.Role == models.LeagueAdmin && (actor.LeagueID == nil || request.LeagueID != *actor.LeagueID || (request.Role != models.ClubManager && request.Role != models.Coach && request.Role != models.DataAnalyst)) {
			return fiber.ErrForbidden
		}
		if request.Status != "pending" {
			return fiber.NewError(409, "This request has already been reviewed")
		}
		var user models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, request.UserID).Error; err != nil {
			return err
		}
		if req.Decision == "approved" {
			var league models.League
			if err := tx.First(&league, request.LeagueID).Error; err != nil {
				return err
			}
			if err := validateRegistrationScope(tx, registrationRequest{Role: request.Role, LeagueID: &request.LeagueID, ClubID: request.ClubID, OrganisationID: request.OrganisationID, CompetitionType: league.CompetitionType}); err != nil {
				return err
			}
			if user.Role != models.Fan {
				return fiber.NewError(409, "The account role has changed. Review its existing access before approval")
			}
			grant := models.RoleGrant{UserID: user.ID, Role: request.Role, StartsAt: time.Now().UTC(), GrantedBy: actor.ID, Source: "administrator"}
			if actor.Role == models.LeagueAdmin {
				grant.Source = "league_manager"
			}
			switch request.Role {
			case models.LeagueAdmin, models.DataAnalyst:
				grant.LeagueID = &request.LeagueID
			case models.ClubManager, models.Coach:
				grant.ClubID = request.ClubID
			case models.AcademyAdmin:
				grant.OrganisationID = request.OrganisationID
			default:
				return fiber.ErrBadRequest
			}
			if err := tx.Create(&grant).Error; err != nil {
				return err
			}
			if err := tx.Model(&user).Updates(map[string]any{"role": request.Role, "club_id": request.ClubID, "league_id": request.LeagueID, "requested_role": ""}).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Model(&user).Update("requested_role", "").Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&request).Updates(map[string]any{"status": req.Decision, "review_notes": req.Notes, "reviewed_by": actor.ID, "reviewed_at": time.Now().UTC()}).Error; err != nil {
			return err
		}
		return tx.Create(&models.AccessAudit{ActorID: &actor.ID, Action: "account_access_" + req.Decision, ResourceType: "account_access_request", ResourceID: id, Purpose: req.Notes, Outcome: "allowed"}).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"status": req.Decision})
}
