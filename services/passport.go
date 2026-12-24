package services

import (
	"afrigoals.com/database"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
	"time"
)

func privatePassportContext(c *fiber.Ctx, write bool) (*models.User, *models.Player, error) {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return nil, nil, fiber.ErrUnauthorized
	}
	id, err := academyID(c, "player_id")
	if err != nil {
		return nil, nil, err
	}
	var player models.Player
	if err := database.DB.First(&player, id).Error; err != nil {
		return nil, nil, academyWriteError(err)
	}
	allowed := middleware.CanReadPrivatePlayer(actor, &player)
	if write {
		allowed = middleware.CanManagePlayer(actor, &player)
	}
	if !allowed {
		return nil, nil, fiber.ErrForbidden
	}
	c.Set("Cache-Control", "private, no-store")
	return actor, &player, nil
}

func passportAudit(tx *gorm.DB, actor uint, player uint, action string) error {
	return tx.Create(&models.AccessAudit{ActorID: &actor, Action: action, ResourceType: "player_passport", ResourceID: player, Purpose: "Authorised registration and safeguarding", Outcome: "allowed"}).Error
}

// This operational projection is restricted even when an underlying profile has
// public match statistics. Audience publication uses a separate approved view.
func GetPrivatePassport(c *fiber.Ctx) error {
	actor, player, err := privatePassportContext(c, false)
	if err != nil {
		return err
	}
	var profile models.PlayerPassport
	education := []models.PlayerEducation{}
	honours := []models.PlayerHonour{}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("player_id=?", player.ID).Find(&profile)
		if result.Error != nil {
			return result.Error
		}
		if err := tx.Where("player_id=?", player.ID).Order("starts_on DESC,id DESC").Find(&education).Error; err != nil {
			return err
		}
		if err := tx.Where("player_id=?", player.ID).Order("awarded_on DESC,id DESC").Find(&honours).Error; err != nil {
			return err
		}
		return passportAudit(tx, actor.ID, player.ID, "private_passport_read")
	})
	if err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(fiber.Map{"player_id": player.ID, "uuid": player.UUID, "name": player.Name, "date_of_birth": player.DateOfBirth, "nationality": player.Nationality, "club_id": player.ClubID, "position": player.Position, "jersey_number": player.JerseyNumber, "profile": profile, "education": education, "honours": honours, "can_edit": middleware.CanManagePlayer(actor, player)})
}

func SavePrivatePassport(c *fiber.Ctx) error {
	actor, player, err := privatePassportContext(c, true)
	if err != nil {
		return err
	}
	var req struct {
		FederationReference string   `json:"federation_reference"`
		RegisteredName      string   `json:"registered_name"`
		Gender              string   `json:"gender"`
		District            string   `json:"district"`
		Region              string   `json:"region"`
		PreferredFoot       string   `json:"preferred_foot"`
		SecondaryPosition   string   `json:"secondary_position"`
		HeightCM            *float64 `json:"height_cm"`
		WeightKG            *float64 `json:"weight_kg"`
		MeasuredOn          string   `json:"measured_on"`
	}
	if c.BodyParser(&req) != nil {
		return fiber.ErrBadRequest
	}
	for _, value := range []string{req.FederationReference, req.RegisteredName, req.Gender, req.District, req.Region, req.SecondaryPosition} {
		if len(value) > 160 {
			return fiber.NewError(400, "Passport fields must not exceed 160 characters")
		}
	}
	if strings.TrimSpace(req.RegisteredName) == "" {
		return fiber.NewError(400, "Registered name is required")
	}
	switch req.PreferredFoot {
	case "", "left", "right", "both", "unknown":
	default:
		return fiber.NewError(400, "Choose a valid preferred foot")
	}
	var measured *time.Time
	if req.MeasuredOn != "" {
		value, err := time.Parse("2006-01-02", req.MeasuredOn)
		if err != nil || value.After(time.Now()) {
			return fiber.NewError(400, "Measurement date must be a valid past or current date")
		}
		measured = &value
	}
	if (req.HeightCM != nil || req.WeightKG != nil) && measured == nil {
		return fiber.NewError(400, "Measurement date is required for height or weight")
	}
	if (req.HeightCM != nil && (*req.HeightCM <= 0 || *req.HeightCM >= 300)) || (req.WeightKG != nil && (*req.WeightKG <= 0 || *req.WeightKG >= 400)) {
		return fiber.NewError(400, "Height or weight is outside the supported range")
	}
	var profile models.PlayerPassport
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var locked models.Player
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&locked, player.ID).Error; err != nil {
			return err
		}
		if err := tx.Where("player_id=?", player.ID).Find(&profile).Error; err != nil {
			return err
		}
		profile.PlayerID = player.ID
		profile.FederationReference = strings.TrimSpace(req.FederationReference)
		profile.RegisteredName = strings.TrimSpace(req.RegisteredName)
		profile.Gender = req.Gender
		profile.District = req.District
		profile.Region = req.Region
		profile.PreferredFoot = req.PreferredFoot
		profile.SecondaryPosition = req.SecondaryPosition
		profile.HeightCM = req.HeightCM
		profile.WeightKG = req.WeightKG
		profile.MeasuredOn = measured
		profile.UpdatedBy = actor.ID
		// Any identity correction requires a fresh independent verification.
		profile.VerificationStatus = "unverified"
		profile.VerificationSource = ""
		profile.VerifiedBy = nil
		profile.VerifiedAt = nil
		if err := tx.Save(&profile).Error; err != nil {
			return err
		}
		return passportAudit(tx, actor.ID, player.ID, "private_passport_updated")
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.JSON(profile)
}

func AddPlayerEducation(c *fiber.Ctx) error {
	actor, player, err := privatePassportContext(c, true)
	if err != nil {
		return err
	}
	var req struct {
		Institution string `json:"institution"`
		CountryCode string `json:"country_code"`
		Region      string `json:"region"`
		Level       string `json:"level"`
		SchoolTeam  string `json:"school_team"`
		Scholarship string `json:"scholarship"`
		StartsOn    string `json:"starts_on"`
		EndsOn      string `json:"ends_on"`
		Source      string `json:"source"`
	}
	if c.BodyParser(&req) != nil {
		return fiber.ErrBadRequest
	}
	if !academyName(req.Institution) || strings.TrimSpace(req.Source) == "" || len(req.Source) > 240 {
		return fiber.NewError(400, "Institution and a record source are required")
	}
	for _, v := range []string{req.Region, req.Level, req.SchoolTeam, req.Scholarship} {
		if len(v) > 240 {
			return fiber.ErrBadRequest
		}
	}
	start, err := time.Parse("2006-01-02", req.StartsOn)
	if err != nil {
		return fiber.NewError(400, "A valid school start date is required")
	}
	var end *time.Time
	if req.EndsOn != "" {
		date, e := time.Parse("2006-01-02", req.EndsOn)
		if e != nil || date.Before(start) {
			return fiber.NewError(400, "The school end date must follow its start date")
		}
		end = &date
	}
	var country models.Country
	if err := database.DB.First(&country, "code=?", req.CountryCode).Error; err != nil {
		return fiber.NewError(400, "Choose a country from the directory")
	}
	education := models.PlayerEducation{PlayerID: player.ID, Institution: strings.TrimSpace(req.Institution), CountryCode: country.Code, Region: req.Region, Level: req.Level, SchoolTeam: req.SchoolTeam, Scholarship: req.Scholarship, StartsOn: start, EndsOn: end, Source: req.Source, CreatedBy: actor.ID}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&education).Error; err != nil {
			return err
		}
		return passportAudit(tx, actor.ID, player.ID, "education_record_added")
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.Status(201).JSON(education)
}

func AddPlayerHonour(c *fiber.Ctx) error {
	actor, player, err := privatePassportContext(c, true)
	if err != nil {
		return err
	}
	var req struct {
		Title        string `json:"title"`
		AwardedOn    string `json:"awarded_on"`
		Organisation string `json:"organisation"`
		Source       string `json:"source"`
	}
	if c.BodyParser(&req) != nil || !academyName(req.Title) || strings.TrimSpace(req.Source) == "" || len(req.Source) > 240 || len(req.Organisation) > 160 {
		return fiber.NewError(400, "An honour title and evidence source are required")
	}
	date, err := time.Parse("2006-01-02", req.AwardedOn)
	if err != nil || date.After(time.Now()) {
		return fiber.NewError(400, "A valid past or current award date is required")
	}
	honour := models.PlayerHonour{PlayerID: player.ID, Title: req.Title, AwardedOn: date, Organisation: req.Organisation, Source: req.Source, CreatedBy: actor.ID}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&honour).Error; err != nil {
			return err
		}
		return passportAudit(tx, actor.ID, player.ID, "honour_record_added")
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.Status(201).JSON(honour)
}
