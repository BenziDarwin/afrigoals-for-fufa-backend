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

func ListProfessionals(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	if actor.Role != models.AfrigoalsAdmin {
		return fiber.ErrForbidden
	}
	rows := []struct {
		models.ProfessionalProfile
		Name string `json:"name"`
		UUID string `json:"uuid"`
	}{}
	query := database.DB.Table("professional_profiles").Select("professional_profiles.*,persons.full_name AS name,persons.uuid").Joins("JOIN persons ON persons.id=professional_profiles.person_id")
	if kind := c.Query("kind"); kind != "" {
		query = query.Where("kind=?", kind)
	}
	if err := query.Order("persons.full_name,professional_profiles.id").Limit(200).Scan(&rows).Error; err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(fiber.Map{"professionals": rows})
}

func CreateProfessional(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	if actor.Role != models.AfrigoalsAdmin {
		return fiber.ErrForbidden
	}
	var req struct {
		PersonID            *uint  `json:"person_id"`
		Name                string `json:"name"`
		Kind                string `json:"kind"`
		FederationReference string `json:"federation_reference"`
		Classification      string `json:"classification"`
		Qualifications      string `json:"qualifications"`
		Status              string `json:"status"`
		Source              string `json:"source"`
	}
	if c.BodyParser(&req) != nil {
		return fiber.ErrBadRequest
	}
	switch req.Kind {
	case "coach", "manager", "referee", "assessor", "commissioner":
	default:
		return fiber.NewError(400, "Choose a professional profile type")
	}
	switch req.Status {
	case "unverified", "active", "inactive", "suspended":
	default:
		return fiber.NewError(400, "Choose a registration status")
	}
	if strings.TrimSpace(req.Source) == "" || len(req.Source) > 240 || len(req.Qualifications) > 2000 || len(req.Classification) > 160 || len(req.FederationReference) > 160 {
		return fiber.NewError(400, "Provide a record source and supported field lengths")
	}
	var profile models.ProfessionalProfile
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var person models.Person
		if req.PersonID != nil {
			if err := tx.First(&person, *req.PersonID).Error; err != nil {
				return err
			}
		} else {
			if !academyName(req.Name) {
				return fiber.NewError(400, "A full name is required for a new person")
			}
			person.FullName = strings.TrimSpace(req.Name)
			if err := tx.Create(&person).Error; err != nil {
				return err
			}
		}
		profile = models.ProfessionalProfile{PersonID: person.ID, Kind: req.Kind, FederationReference: req.FederationReference, Classification: req.Classification, Qualifications: req.Qualifications, Status: req.Status, Source: req.Source, CreatedBy: actor.ID}
		if err := tx.Create(&profile).Error; err != nil {
			return err
		}
		return tx.Create(&models.AccessAudit{ActorID: &actor.ID, Action: "professional_registered", ResourceType: "person", ResourceID: person.ID, Purpose: "Professional registration", Outcome: "allowed"}).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.Status(201).JSON(profile)
}

func TeamStaffAppointments(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	id, err := academyID(c, "club_id")
	if err != nil {
		return err
	}
	if !middleware.CanReadClub(actor, id) {
		return fiber.ErrForbidden
	}
	records := []models.StaffAppointment{}
	if err := database.DB.Where("club_id=?", id).Order("starts_on DESC,id DESC").Find(&records).Error; err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(fiber.Map{"appointments": records})
}

func AddStaffAppointment(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	club, err := academyID(c, "club_id")
	if err != nil {
		return err
	}
	if !middleware.CanManageClub(actor, club) {
		return fiber.ErrForbidden
	}
	var req struct {
		PersonID         uint   `json:"person_id"`
		Role             string `json:"role"`
		StartsOn         string `json:"starts_on"`
		EndsOn           string `json:"ends_on"`
		LicenceReference string `json:"licence_reference"`
		Source           string `json:"source"`
	}
	if c.BodyParser(&req) != nil || req.PersonID == 0 || strings.TrimSpace(req.Source) == "" || len(req.Source) > 240 || len(req.LicenceReference) > 160 {
		return fiber.ErrBadRequest
	}
	kind := "coach"
	switch req.Role {
	case "head_coach", "assistant_coach", "development_coach":
	case "team_manager", "academy_manager":
		kind = "manager"
	default:
		return fiber.NewError(400, "Choose a staff role")
	}
	start, err := time.Parse("2006-01-02", req.StartsOn)
	if err != nil {
		return fiber.NewError(400, "Provide the appointment start date")
	}
	var end *time.Time
	if req.EndsOn != "" {
		date, e := time.Parse("2006-01-02", req.EndsOn)
		if e != nil || date.Before(start) {
			return fiber.ErrBadRequest
		}
		end = &date
	}
	var professional models.ProfessionalProfile
	if database.DB.Where("person_id=? AND kind=? AND status='active'", req.PersonID, kind).First(&professional).Error != nil {
		return fiber.NewError(400, "An active registered professional of the appropriate type is required")
	}
	record := models.StaffAppointment{PersonID: req.PersonID, ClubID: club, Role: req.Role, StartsOn: start, EndsOn: end, LicenceReference: req.LicenceReference, Source: req.Source, CreatedBy: actor.ID}
	if err := database.DB.Create(&record).Error; err != nil {
		return academyWriteError(err)
	}
	return c.Status(201).JSON(record)
}

func MatchAppointments(c *fiber.Ctx) error {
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
	if !middleware.CanAnalyseMatch(actor, &match) && !middleware.CanReadClub(actor, match.HomeClubID) && !middleware.CanReadClub(actor, match.AwayClubID) {
		return fiber.ErrForbidden
	}
	records := []models.MatchAppointment{}
	if err := database.DB.Where("match_id=?", id).Order("id").Find(&records).Error; err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(fiber.Map{"appointments": records})
}

func AddMatchAppointment(c *fiber.Ctx) error {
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
	var req struct {
		PersonID uint   `json:"person_id"`
		ClubID   *uint  `json:"club_id"`
		Role     string `json:"role"`
		Source   string `json:"source"`
	}
	if c.BodyParser(&req) != nil || req.PersonID == 0 || strings.TrimSpace(req.Source) == "" || len(req.Source) > 240 {
		return fiber.ErrBadRequest
	}
	if req.ClubID != nil {
		if *req.ClubID != match.HomeClubID && *req.ClubID != match.AwayClubID {
			return fiber.ErrBadRequest
		}
		if !middleware.CanManageClub(actor, *req.ClubID) {
			return fiber.ErrForbidden
		}
		switch req.Role {
		case "head_coach", "assistant_coach", "team_manager":
		default:
			return fiber.ErrBadRequest
		}
		var count int64
		if err := database.DB.Model(&models.StaffAppointment{}).Where("person_id=? AND club_id=? AND role=? AND starts_on<=?::date AND (ends_on IS NULL OR ends_on>=?::date)", req.PersonID, *req.ClubID, req.Role, match.Date, match.Date).Count(&count).Error; err != nil {
			return fiber.ErrInternalServerError
		}
		if count == 0 {
			return fiber.NewError(400, "No dated staff appointment covers this match")
		}
	} else {
		if actor.Role != models.AfrigoalsAdmin && (match.LeagueID == nil || !middleware.CanManageLeague(actor, *match.LeagueID)) {
			return fiber.ErrForbidden
		}
		kind := "referee"
		switch req.Role {
		case "referee", "assistant_referee_1", "assistant_referee_2", "fourth_official", "var", "avar":
		case "assessor":
			kind = "assessor"
		case "commissioner":
			kind = "commissioner"
		default:
			return fiber.ErrBadRequest
		}
		var professional models.ProfessionalProfile
		if database.DB.Where("person_id=? AND kind=? AND status='active'", req.PersonID, kind).First(&professional).Error != nil {
			return fiber.NewError(400, "An active professional registration is required")
		}
	}
	record := models.MatchAppointment{MatchID: id, PersonID: req.PersonID, ClubID: req.ClubID, Role: req.Role, Source: req.Source, CreatedBy: actor.ID}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&record).Error; err != nil {
			return err
		}
		return tx.Create(&models.AccessAudit{ActorID: &actor.ID, Action: "match_appointment_recorded", ResourceType: "match", ResourceID: id, Purpose: "Match official and staff traceability", Outcome: "allowed"}).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.Status(201).JSON(record)
}
