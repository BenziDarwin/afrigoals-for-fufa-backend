package routes

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"afrigoals.com/database"
	"afrigoals.com/internal/testdb"
	"afrigoals.com/models"
	"github.com/gofiber/fiber/v2"
)

func TestAcademyFoundationIntegration(t *testing.T) {
	tx := testdb.Academy(t)
	prior := database.DB
	database.DB = tx
	defer func() { database.DB = prior }()
	admin := models.User{Email: "academy-admin@example.invalid", FullName: "Synthetic Admin", Password: "unused-test-password", Role: models.AfrigoalsAdmin}
	if err := tx.Create(&admin).Error; err != nil {
		t.Fatal(err)
	}
	league := models.League{Name: "Synthetic Academy League", Country: "Uganda"}
	if err := tx.Create(&league).Error; err != nil {
		t.Fatal(err)
	}
	legacyTeam := models.Club{Name: "Synthetic Senior Team", Country: "Uganda", TeamType: "club"}
	if err := tx.Create(&legacyTeam).Error; err != nil {
		t.Fatal(err)
	}
	legacyPlayer := models.Player{Name: "Synthetic Player", ClubID: legacyTeam.ID, JerseyNumber: 7, Position: "Midfielder", Nationality: "Uganda", DateOfBirth: time.Date(2008, 1, 1, 0, 0, 0, 0, time.UTC)}
	if err := tx.Create(&legacyPlayer).Error; err != nil {
		t.Fatal(err)
	}
	oldUUID := legacyPlayer.UUID
	var preserved models.Player
	if err := tx.First(&preserved, legacyPlayer.ID).Error; err != nil || preserved.UUID != oldUUID || preserved.ClubID != legacyTeam.ID {
		t.Fatalf("migration changed legacy identity or affiliation: %v", err)
	}
	actor := admin
	app := fiber.New(fiber.Config{ErrorHandler: func(c *fiber.Ctx, err error) error {
		status := 500
		if httpError, ok := err.(*fiber.Error); ok {
			status = httpError.Code
		}
		return c.Status(status).JSON(fiber.Map{"error": err.Error()})
	}})
	api := app.Group("/api/v1", func(c *fiber.Ctx) error {
		if actor.ID == 0 {
			return fiber.ErrUnauthorized
		}
		c.Locals("user", actor)
		return c.Next()
	})
	registerAcademyRoutes(api)
	request := func(method, path, body string, status int) map[string]any {
		t.Helper()
		if err := tx.SavePoint("academy_request").Error; err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		response, err := app.Test(req, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		var data map[string]any
		if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != status {
			t.Fatalf("%s %s expected %d, got %d: %+v", method, path, status, response.StatusCode, data)
		}
		if status >= 400 {
			if err := tx.RollbackTo("academy_request").Error; err != nil {
				t.Fatal(err)
			}
		}
		return data
	}
	createdID := func(data map[string]any, key string) uint {
		t.Helper()
		return uint(data["data"].(map[string]any)[key].(map[string]any)["id"].(float64))
	}
	orgBody := `{"name":"Synthetic Academy","kind":"academy","country_code":"UG"}`
	orgID := createdID(request("POST", "/organisations", orgBody, 201), "organisation")
	request("POST", "/organisations", orgBody, 409)
	orgPath := fmt.Sprintf("/organisations/%d/teams", orgID)
	firstTeam := createdID(request("POST", orgPath, `{"name":"Synthetic Academy Squad A"}`, 201), "team")
	request("POST", orgPath, `{"name":"Synthetic Academy Squad B"}`, 201)
	teams := request("GET", orgPath, "", 200)["data"].(map[string]any)["teams"].([]any)
	if len(teams) != 2 {
		t.Fatal("academy did not retain both squads")
	}
	seasonPath := fmt.Sprintf("/leagues/%d/seasons", league.ID)
	seasonID := createdID(request("POST", seasonPath, `{"name":"Synthetic Season","starts_on":"2027-01-01","ends_on":"2027-04-30"}`, 201), "season")
	request("POST", seasonPath, `{"name":"Invalid","starts_on":"2027-02-01","ends_on":"2027-01-01"}`, 400)
	categoryPath := fmt.Sprintf("/seasons/%d/categories", seasonID)
	request("POST", categoryPath, `{"name":"Missing cutoff","maximum_age":16}`, 400)
	categoryID := createdID(request("POST", categoryPath, `{"name":"Synthetic Category","minimum_age":12,"maximum_age":16,"eligibility_date":"2027-01-01"}`, 201), "category")
	rulePath := fmt.Sprintf("/seasons/%d/rules", seasonID)
	ruleBody := fmt.Sprintf(`{"age_category_id":%d,"name":"Synthetic rules","duration_minutes":50,"starting_players":7,"maximum_squad_size":14,"maximum_substitutions":4,"points_for_win":3,"points_for_draw":1,"points_for_loss":0}`, categoryID)
	ruleID := createdID(request("POST", rulePath, ruleBody, 201), "rule")
	secondRule := request("POST", rulePath, strings.Replace(ruleBody, `"duration_minutes":50`, `"duration_minutes":60`, 1), 201)
	if secondRule["data"].(map[string]any)["rule"].(map[string]any)["version"] != float64(2) {
		t.Fatal("rules were not versioned")
	}
	entryPath := fmt.Sprintf("/seasons/%d/entries", seasonID)
	entryBody := fmt.Sprintf(`{"club_id":%d,"age_category_id":%d,"rule_id":%d}`, firstTeam, categoryID, ruleID)
	request("POST", entryPath, entryBody, 201)
	request("POST", entryPath, entryBody, 409)
	request("POST", entryPath, fmt.Sprintf(`{"club_id":%d,"age_category_id":%d,"rule_id":999999999}`, legacyTeam.ID, categoryID), 400)
	var initialRule models.CompetitionRule
	if err := tx.First(&initialRule, ruleID).Error; err != nil || initialRule.DurationMinutes != 50 {
		t.Fatal("creating a new rule version changed the old version")
	}
	configurationPath := fmt.Sprintf("/seasons/%d/configuration", seasonID)
	request("GET", configurationPath, "", 200)
	actor.Role = models.LeagueAdmin
	otherLeague := league.ID + 999999
	actor.LeagueID = &otherLeague
	request("GET", configurationPath, "", 403)
	request("POST", "/organisations", `{"name":"Forbidden","kind":"academy","country_code":"UG"}`, 403)
	actor.LeagueID = &league.ID
	request("GET", configurationPath, "", 200)
	actor.ID = 0
	request("GET", configurationPath, "", 401)
}
