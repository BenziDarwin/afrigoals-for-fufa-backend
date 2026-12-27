package services

import (
	"afrigoals.com/database"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"net/http/httptest"
	"os"
	"testing"
)

// Explicit opt-in only. All handlers run inside a PostgreSQL read-only transaction.
func TestPublicFootballReadOnlyStoredData(t *testing.T) {
	if os.Getenv("AFRIGOALS_PUBLIC_READONLY_VERIFY") != "1" {
		t.Skip("Read-only stored-data verification is opt-in")
	}
	env, err := godotenv.Read("../.env")
	if err != nil {
		t.Fatal("Cannot read configured database settings")
	}
	db, err := gorm.Open(postgres.Open(env["DATABASE_URL"]), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("Cannot connect to configured database")
	}
	pool, _ := db.DB()
	defer pool.Close()
	tx := db.Begin(&sql.TxOptions{ReadOnly: true})
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	prior := database.DB
	database.DB = tx
	defer func() { database.DB = prior }()
	app := fiber.New()
	app.Get("/matches", PublicFixtures)
	app.Get("/matches/:id", PublicFixture)
	app.Get("/catalog", PublicFootballCatalog)
	app.Get("/matches/:id/insights", PublicMatchInsights)
	read := func(path string, target any) {
		t.Helper()
		resp, err := app.Test(httptest.NewRequest("GET", path, nil), 30000)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("%s returned %d", path, resp.StatusCode)
		}
		if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
			t.Fatal(err)
		}
	}
	var list struct {
		Matches []publicFixture `json:"matches"`
	}
	read("/matches", &list)
	var catalog struct {
		Clubs   []json.RawMessage `json:"clubs"`
		Leagues []json.RawMessage `json:"leagues"`
	}
	read("/catalog", &catalog)
	total := 0
	for _, m := range list.Matches {
		total += m.EventCount
	}
	t.Logf("Read-only HTTP handlers returned %d matches, %d clubs, %d leagues, %d analyst events", len(list.Matches), len(catalog.Clubs), len(catalog.Leagues), total)
	if len(list.Matches) > 0 {
		var detail struct {
			Statistics publicMatchStats `json:"statistics"`
		}
		read("/matches/"+fmt.Sprint(list.Matches[0].ID), &detail)
		if detail.Statistics.Total != list.Matches[0].EventCount {
			t.Fatal("Detail and list event counts disagree")
		}
		t.Logf("Latest match: %d events, %d zone-tagged, %d unassigned", detail.Statistics.Total, detail.Statistics.ZoneTagged, detail.Statistics.Unassigned)
		var insights struct {
			Lineups       []publicMatchLineup `json:"lineups"`
			Substitutions []substitutionView  `json:"substitutions"`
		}
		read("/matches/"+fmt.Sprint(list.Matches[0].ID)+"/insights", &insights)
		if len(insights.Lineups) != 2 || len(insights.Lineups[0].Starting) != 11 {
			t.Fatal("Match lineups were not returned")
		}
		t.Logf("Verified %d actual lineups, %d/%d starters, %d/%d substitutes", len(insights.Lineups), len(insights.Lineups[0].Starting), len(insights.Lineups[1].Starting), len(insights.Lineups[0].Substitutes), len(insights.Lineups[1].Substitutes))
	}
}
