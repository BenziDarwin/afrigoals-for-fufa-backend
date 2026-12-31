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
	app.Get("/competitions/:league_id", PublicCompetitionOverview)
	app.Get("/seasons/:season_id", PublicCompetitionSeason)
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
	var historicalSeasonID uint
	if err := tx.Table("competition_seasons").Select("id").Where("historical_import->>'import_key'=?", "fufa-academies-2026-verified-v1").Limit(1).Scan(&historicalSeasonID).Error; err != nil {
		t.Fatal(err)
	}
	if historicalSeasonID != 0 {
		var historical struct {
			Tables   map[string][]publicStanding `json:"tables"`
			Slots    []competitionFixtureSlot    `json:"slots"`
			Fixtures []publicFixture             `json:"fixtures"`
		}
		read("/seasons/"+fmt.Sprint(historicalSeasonID), &historical)
		if len(historical.Tables["Kampala"]) != 10 || len(historical.Tables["Buganda"]) != 10 || len(historical.Fixtures) != 26 {
			t.Fatal("Historical season groups or fixture count disagree with verified manifest")
		}
		results := 0
		finals := 0
		for _, m := range historical.Fixtures {
			if m.HomeScore != nil && m.AwayScore != nil {
				results++
			}
		}
		for _, slot := range historical.Slots {
			if slot.Stage == "knockout" && slot.WinnerClubID != nil {
				finals++
			}
		}
		if results != 16 || finals != 1 {
			t.Fatal("Historical results or final winner were not preserved")
		}
		t.Logf("Verified imported season %d: two groups of 10, 26 fixtures, 16 results, confirmed final winner", historicalSeasonID)
		for _, m := range historical.Fixtures {
			if m.SeasonID == nil || *m.SeasonID != historicalSeasonID || m.CompetitionFormat != "groups_knockout" {
				t.Fatal("Fixture lost its season or effective competition format")
			}
		}
		var overview struct {
			Season struct {
				ID uint `json:"id"`
			} `json:"season"`
			Fixtures []publicFixture `json:"fixtures"`
		}
		var leagueID uint
		if err := tx.Table("competition_seasons").Select("league_id").Where("id=?", historicalSeasonID).Scan(&leagueID).Error; err != nil {
			t.Fatal(err)
		}
		read("/competitions/"+fmt.Sprint(leagueID), &overview)
		if overview.Season.ID != historicalSeasonID || len(overview.Fixtures) != 26 {
			t.Fatal("Competition did not open its latest configured season")
		}
		var membership struct {
			Clubs []struct {
				ID        uint   `json:"id"`
				Kind      string `json:"organisation_kind"`
				LeagueIDs []uint `json:"league_ids"`
			} `json:"clubs"`
			Leagues []struct {
				ID       uint   `json:"id"`
				Format   string `json:"competition_format"`
				LatestID *uint  `json:"latest_season_id"`
			} `json:"leagues"`
		}
		read("/catalog", &membership)
		academyTeams := 0
		for _, club := range membership.Clubs {
			for _, id := range club.LeagueIDs {
				if id == leagueID {
					academyTeams++
					if club.Kind != "academy" {
						t.Fatal("Academy team directory lost organisation category")
					}
				}
			}
		}
		if academyTeams != 20 {
			t.Fatalf("Expected 20 linked academy teams, got %d", academyTeams)
		}
		for _, league := range membership.Leagues {
			if league.Format == "" {
				t.Fatal("Competition has no format")
			}
			if league.ID == leagueID && (league.LatestID == nil || *league.LatestID != historicalSeasonID) {
				t.Fatal("Catalog lost latest season")
			}
		}
		var legacy struct {
			Season struct {
				ID     uint   `json:"id"`
				Format string `json:"competition_format"`
			} `json:"season"`
			Fixtures []publicFixture `json:"fixtures"`
		}
		read("/competitions/1", &legacy)
		if legacy.Season.ID != 0 || legacy.Season.Format != "league" {
			t.Fatal("Legacy competition fallback should be an unassigned league season")
		}
		for _, m := range legacy.Fixtures {
			if m.CompetitionID == nil || *m.CompetitionID != 1 {
				t.Fatal("Competition fixture list mixed unrelated leagues")
			}
		}
		t.Log("Verified competition routing, fixture season metadata, linked academy directory and legacy league fallback")

	}

}
