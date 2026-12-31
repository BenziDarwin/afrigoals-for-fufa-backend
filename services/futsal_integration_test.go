package services

import (
	"afrigoals.com/database"
	"afrigoals.com/models"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// Fixtures are isolated inside a transaction and always rolled back.
func TestFutsalWorkflowRollback(t *testing.T) {
	if os.Getenv("AFRIGOALS_FUTSAL_VERIFY") != "1" {
		t.Skip("Opt-in rollback-only integration test")
	}
	env, err := godotenv.Read("../.env")
	if err != nil {
		t.Fatal("Cannot read database configuration")
	}
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: env["DATABASE_URL"], PreferSimpleProtocol: true}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("Cannot connect to configured database")
	}
	pool, _ := db.DB()
	defer pool.Close()
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	original := database.DB
	database.DB = tx
	defer func() { database.DB = original }()
	tx.Exec("SET LOCAL lock_timeout='5s'; SET LOCAL statement_timeout='30s'")
	suffix := fmt.Sprint(time.Now().UnixNano())
	league := models.League{Name: "Futsal rollback " + suffix, Country: "Uganda", Discipline: "futsal", CompetitionType: "club", CompetitionFormat: "league"}
	if err := tx.Create(&league).Error; err != nil {
		t.Fatal(err)
	}
	home, away := models.Club{Name: "Futsal home " + suffix, Discipline: "futsal"}, models.Club{Name: "Futsal away " + suffix, Discipline: "futsal"}
	if err := tx.Create(&home).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Create(&away).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Model(&league).Association("Clubs").Append(&home, &away); err != nil {
		t.Fatal(err)
	}
	match := models.Match{LeagueID: &league.ID, HomeClubID: home.ID, AwayClubID: away.ID, Date: time.Now()}
	if err := tx.Create(&match).Error; err != nil {
		t.Fatal(err)
	}
	if match.Discipline != "futsal" || match.GameSettings.StartingPlayers != 5 {
		t.Fatal("match did not inherit futsal settings")
	}
	league.GameSettings.StartingPlayers = 6
	if err := tx.Save(&league).Error; err != nil {
		t.Fatal(err)
	}
	var stored models.Match
	if err := tx.First(&stored, match.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.GameSettings.StartingPlayers != 5 {
		t.Fatal("league edit rewrote historical match settings")
	}
	if validateGameLineup(tx, match.ID, home.ID, 6, 0, nil) == nil {
		t.Fatal("six starters accepted for five-a-side match")
	}
	app := fiber.New()
	var auditor models.User
	if err := tx.Where("role=?", models.AfrigoalsAdmin).First(&auditor).Error; err != nil {
		t.Fatal("Missing audit actor")
	}
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user", models.User{ID: auditor.ID, Role: models.LeagueAdmin, LeagueID: &league.ID})
		return c.Next()
	})
	app.Put("/settings/:league_id", SetCompetitionFormat)
	app.Get("/settings/:league_id", GetCompetitionFormat)
	settings := models.DefaultGameSettings("futsal")
	settings.StartingPlayers = 6
	body, _ := json.Marshal(map[string]any{"discipline": "futsal", "game_settings": settings, "competition_format": "league", "competition_type": "club"})
	request := httptest.NewRequest("PUT", fmt.Sprintf("/settings/%d", league.ID), strings.NewReader(string(body)))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request, 30000)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 {
		var result any
		json.NewDecoder(response.Body).Decode(&result)
		t.Fatalf("manager settings save failed: %v", result)
	}
	response.Body.Close()
	response, err = app.Test(httptest.NewRequest("GET", "/settings/6", nil), 30000)
	if err != nil || response.StatusCode != 403 {
		t.Fatal("foreign league configuration accessible")
	}
	response.Body.Close()
	var configured models.League
	if err := tx.First(&configured, league.ID).Error; err != nil || configured.GameSettings.StartingPlayers != 6 {
		t.Fatal("manager rule settings not persisted")
	}

	app.Get("/competitions/:league_id", PublicCompetitionOverview)
	app.Get("/matches/:id", PublicFixture)
	app.Get("/catalog", PublicFootballCatalog)
	for _, path := range []string{fmt.Sprintf("/competitions/%d", league.ID), fmt.Sprintf("/matches/%d", match.ID), "/catalog"} {
		response, err := app.Test(httptest.NewRequest("GET", path, nil), 30000)
		if err != nil {
			t.Fatal(err)
		}
		var payload map[string]any
		err = json.NewDecoder(response.Body).Decode(&payload)
		response.Body.Close()
		if err != nil || response.StatusCode != 200 {
			t.Fatalf("%s failed: %d %v", path, response.StatusCode, payload)
		}
		if item, ok := payload["match"].(map[string]any); ok && item["discipline"] != "futsal" {
			t.Fatal("public match lost discipline")
		}
		if item, ok := payload["competition"].(map[string]any); ok && item["discipline"] != "futsal" {
			t.Fatal("public competition lost discipline")
		}
	}
}
