package services

import (
	"afrigoals.com/database"
	"afrigoals.com/internal/testdb"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegistrationCatalogueAndApprovalIntegration(t *testing.T) {
	tx := testdb.Academy(t)
	prior := database.DB
	database.DB = tx
	defer func() { database.DB = prior }()
	var admin models.User
	var team models.Club
	if err := tx.Where("role=?", models.AfrigoalsAdmin).First(&admin).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.First(&team).Error; err != nil {
		t.Fatal(err)
	}
	league := models.League{Name: "Synthetic Approved Club Competition", Country: "Uganda", CompetitionType: "club", SignupEnabled: true}
	if err := tx.Create(&league).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("INSERT INTO club_leagues(club_id,league_id) VALUES (?,?)", team.ID, league.ID).Error; err != nil {
		t.Fatal(err)
	}
	request := registrationRequest{Email: "requested-coach@example.invalid", FullName: "Synthetic Requested Coach", Password: "SyntheticPassword123", Role: models.Coach, LeagueID: &league.ID, ClubID: &team.ID, CompetitionType: "club"}
	user, err := registerCatalogAccount(tx, request)
	if err != nil {
		t.Fatal(err)
	}
	if user.Role != models.Fan || user.ClubID != nil || user.LeagueID != nil || user.RequestedRole != models.Coach {
		t.Fatal("signup granted unapproved professional authority")
	}
	if middleware.CanReadClub(user, team.ID) {
		t.Fatal("pending coach can access private team records")
	}
	var access models.AccountAccessRequest
	if err := tx.Where("user_id=?", user.ID).First(&access).Error; err != nil {
		t.Fatal(err)
	}
	actor := admin
	app := fiber.New()
	api := app.Group("/api/v1", func(c *fiber.Ctx) error { c.Locals("user", actor); return c.Next() }, middleware.AudienceAccessBoundary())
	api.Get("/admin/competition-catalog", middleware.AdminOnly(), AdminCompetitionCatalog)
	api.Post("/admin/access-requests/:request_id/review", middleware.AdminOnly(), ReviewAccountAccessRequest)
	api.Get("/my/access-requests", ListAccountAccessRequests)
	api.Get("/leagues", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"private": "internal directory"}) })
	httpRequest := func(method, path, body string, status int) map[string]any {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		response, e := app.Test(r, -1)
		if e != nil {
			t.Fatal(e)
		}
		defer response.Body.Close()
		if response.StatusCode != status {
			t.Fatalf("%s %s got %d expected %d", method, path, response.StatusCode, status)
		}
		data := map[string]any{}
		if status < 400 {
			if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
				t.Fatal(err)
			}
		}
		return data
	}
	actor = *user
	httpRequest("GET", "/leagues", "", 403)
	httpRequest("GET", "/admin/competition-catalog", "", 403)
	own := httpRequest("GET", "/my/access-requests", "", 200)
	if len(own["requests"].([]any)) != 1 {
		t.Fatal("pending request not visible to account owner")
	}
	actor = admin
	reviewPath := fmt.Sprintf("/admin/access-requests/%d/review", access.ID)
	httpRequest("POST", reviewPath, `{"decision":"approved","notes":"Synthetic coaching appointment verified"}`, 200)
	if err := tx.First(user, user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if user.Role != models.Coach || user.ClubID == nil || *user.ClubID != team.ID || !middleware.CanReadClub(user, team.ID) || middleware.CanManageClub(user, team.ID) {
		t.Fatal("approved coach scope is incorrect")
	}
	httpRequest("POST", reviewPath, `{"decision":"rejected","notes":"A second review must not overwrite the first"}`, 409)
	invalid := request
	invalid.Email = "mismatched-category@example.invalid"
	invalid.CompetitionType = "academy"
	if _, err := registerCatalogAccount(tx, invalid); err == nil {
		t.Fatal("mismatched competition category accepted")
	}
	invalid.CompetitionType = "club"
	unknown := uint(99999)
	invalid.ClubID = &unknown
	if _, err := registerCatalogAccount(tx, invalid); err == nil {
		t.Fatal("foreign team accepted")
	}
	invalid = request
	invalid.Email = "arbitrary-league@example.invalid"
	invalid.Role = models.LeagueAdmin
	invalid.LeagueID = nil
	invalid.ClubID = nil
	if _, err := registerCatalogAccount(tx, invalid); err == nil {
		t.Fatal("public signup created a free-text league")
	}
	for _, role := range []models.UserRole{models.Fan, models.Media, models.Scout} {
		registered, err := registerCatalogAccount(tx, registrationRequest{Email: string(role) + "-signup@example.invalid", FullName: "Synthetic Standard Account", Password: "SyntheticPassword123", Role: role})
		if err != nil || registered.Role != role {
			t.Fatalf("standard signup %s failed: %v", role, err)
		}
	}
	if err := tx.Model(&league).Update("signup_enabled", false).Error; err != nil {
		t.Fatal(err)
	}
	request.Email = "closed-competition@example.invalid"
	if _, err := registerCatalogAccount(tx, request); err == nil {
		t.Fatal("closed competition accepted new request")
	}
	academy := models.Organisation{Name: "Synthetic Scoped Academy", Kind: "academy", CountryCode: "UG", CreatedBy: admin.ID}
	if err := tx.Create(&academy).Error; err != nil {
		t.Fatal(err)
	}
	academyLeague := models.League{Name: "Synthetic Academy Competition", Country: "Uganda", CompetitionType: "academy", SignupEnabled: true}
	if err := tx.Create(&academyLeague).Error; err != nil {
		t.Fatal(err)
	}
	squad := models.Club{Name: "Synthetic Academy Squad", Country: "Uganda", TeamType: "club", OrganisationID: &academy.ID}
	if err := tx.Create(&squad).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("INSERT INTO club_leagues(club_id,league_id) VALUES (?,?)", squad.ID, academyLeague.ID).Error; err != nil {
		t.Fatal(err)
	}
	manager, err := registerCatalogAccount(tx, registrationRequest{Email: "academy-manager@example.invalid", FullName: "Synthetic Academy Manager", Password: "SyntheticPassword123", Role: models.AcademyAdmin, LeagueID: &academyLeague.ID, OrganisationID: &academy.ID, CompetitionType: "academy"})
	if err != nil {
		t.Fatal(err)
	}
	if middleware.CanManageClub(manager, squad.ID) {
		t.Fatal("unapproved academy manager has squad authority")
	}
	var academyRequest models.AccountAccessRequest
	if err := tx.Where("user_id=?", manager.ID).First(&academyRequest).Error; err != nil {
		t.Fatal(err)
	}
	httpRequest("POST", fmt.Sprintf("/admin/access-requests/%d/review", academyRequest.ID), `{"decision":"approved","notes":"Synthetic academy authority verified"}`, 200)
	if err := tx.First(manager, manager.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !middleware.CanManageClub(manager, squad.ID) || middleware.CanManageClub(manager, team.ID) {
		t.Fatal("academy approval escaped its organisation scope")
	}
	international := models.League{Name: "Synthetic International Competition", Country: "Uganda", CompetitionType: "international", SignupEnabled: true}
	if err := tx.Create(&international).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("INSERT INTO club_leagues(club_id,league_id) VALUES (?,?)", team.ID, international.ID).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := registerCatalogAccount(tx, registrationRequest{Email: "wrong-national-team@example.invalid", FullName: "Synthetic International Coach", Password: "SyntheticPassword123", Role: models.Coach, LeagueID: &international.ID, ClubID: &team.ID, CompetitionType: "international"}); err == nil {
		t.Fatal("a club team was accepted as a national team")
	}
}
