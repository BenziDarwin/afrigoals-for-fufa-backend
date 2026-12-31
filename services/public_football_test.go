package services

import (
	"afrigoals.com/database"
	"afrigoals.com/internal/testdb"
	"afrigoals.com/models"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPublicFootballPublicationIsolation(t *testing.T) {
	tx := testdb.Academy(t)
	prior := database.DB
	database.DB = tx
	defer func() { database.DB = prior }()
	app := fiber.New()
	app.Get("/matches", PublicFixtures)
	app.Get("/matches/:id", PublicFixture)
	app.Get("/matches/:id/insights", PublicMatchInsights)
	app.Get("/articles", PublicArticles)
	app.Get("/articles/:slug", PublicArticle)
	request := func(path string, status int) string {
		t.Helper()
		resp, err := app.Test(httptest.NewRequest("GET", path, nil))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var body json.RawMessage
		if err = json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != status {
			t.Fatalf("%s got %d: %s", path, resp.StatusCode, body)
		}
		return string(body)
	}
	if body := request("/matches", 200); !strings.Contains(body, `"home_name"`) {
		t.Fatal("Stored fixture missing", body)
	}
	request("/matches/1", 200)
	insights := request("/matches/1/insights", 200)
	if !strings.Contains(insights, `"club_name":"Synthetic legacy home"`) ||
		!strings.Contains(insights, `"name":"Synthetic legacy player"`) ||
		strings.Contains(insights, `"date_of_birth"`) ||
		strings.Contains(insights, `"unavailable"`) {
		t.Fatal("Invalid public match insights projection", insights)
	}
	request("/matches/not-an-id", 404)
	var match models.Match
	var admin models.User
	tx.First(&match)
	tx.Where("role=?", models.AfrigoalsAdmin).First(&admin)
	now := time.Now().UTC().Add(-time.Minute)
	publication := models.MatchPublication{MatchID: match.ID, Headline: "Approved headline", Summary: "Approved public summary", MediaNotes: "PRIVATE MEDIA NOTES", PublishedBy: admin.ID, PublishedAt: now}
	if err := tx.Create(&publication).Error; err != nil {
		t.Fatal(err)
	}
	body := request(fmt.Sprintf("/matches/%d", match.ID), 200)
	if !strings.Contains(body, "Approved public summary") || strings.Contains(body, "PRIVATE MEDIA") || strings.Contains(body, "players") {
		t.Fatal("Invalid public projection", body)
	}
	future := time.Now().UTC().Add(time.Hour)
	tx.Model(&publication).Update("published_at", future)
	body = request(fmt.Sprintf("/matches/%d", match.ID), 200)
	if strings.Contains(body, "Approved public summary") {
		t.Fatal("Inactive brief leaked", body)
	}
	tx.Model(&publication).Updates(map[string]any{"published_at": now, "withdrawn_at": now})
	body = request(fmt.Sprintf("/matches/%d", match.ID), 200)
	if strings.Contains(body, "Approved public summary") {
		t.Fatal("Inactive brief leaked", body)
	}
	for _, a := range []models.Article{{Title: "Draft", Slug: "draft", Published: false}, {Title: "Scheduled", Slug: "future", Published: true, PublishedAt: &future}, {Title: "Live article", Slug: "live", Content: "Public content", Published: true, PublishedAt: &now}} {
		if err := tx.Create(&a).Error; err != nil {
			t.Fatal(err)
		}
	}
	body = request("/articles", 200)
	if strings.Contains(body, `"slug":"draft"`) || strings.Contains(body, `"slug":"future"`) || !strings.Contains(body, `"slug":"live"`) {
		t.Fatal("Article publication filter failed", body)
	}
	request("/articles/draft", 404)
	request("/articles/future", 404)
	body = request("/articles/live", 200)
	if !strings.Contains(body, "Public content") {
		t.Fatal(body)
	}
}

func TestCalculatePublicStandings(t *testing.T) {
	standings := calculatePublicStandings(
		[]publicStandingTeam{{ID: 1, Name: "Alpha"}, {ID: 2, Name: "Beta"}, {ID: 3, Name: "Gamma"}, {ID: 4, Name: "Delta"}},
		[]publicStandingResult{
			{HomeID: 1, AwayID: 2, HomeScore: 2, AwayScore: 0},
			{HomeID: 2, AwayID: 3, HomeScore: 1, AwayScore: 1},
			{HomeID: 3, AwayID: 1, HomeScore: 3, AwayScore: 0},
		},
	)
	if len(standings) != 4 {
		t.Fatalf("Expected all competition teams, got %d", len(standings))
	}
	if standings[0].ClubName != "Gamma" || standings[0].Points != 4 || standings[0].GoalDifference != 3 {
		t.Fatalf("Incorrect top team: %+v", standings[0])
	}
	if standings[1].ClubName != "Alpha" || standings[1].Played != 2 || standings[1].Won != 1 || standings[1].Lost != 1 {
		t.Fatalf("Incorrect second team: %+v", standings[1])
	}
	if standings[3].ClubName != "Delta" || standings[3].Played != 0 || standings[3].Position != 4 {
		t.Fatalf("Incorrect unplayed team: %+v", standings[3])
	}
}

func TestPublicFootballQueryProjection(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=127.0.0.1 user=unused dbname=unused", PreferSimpleProtocol: true}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	fixtures := publicFixturesQuery(db).Find(&[]publicFixture{}).Statement.SQL.String()
	for _, required := range []string{"p.withdrawn_at IS NULL", "p.published_at <=", "m.deleted_at IS NULL", "h.deleted_at IS NULL", "a.deleted_at IS NULL"} {
		if !strings.Contains(fixtures, required) {
			t.Fatalf("Missing gate %s: %s", required, fixtures)
		}
	}
	for _, private := range []string{"media_notes", "players", "analysts", "users"} {
		if strings.Contains(fixtures, private) {
			t.Fatalf("Private field %s in public query", private)
		}
	}
	articles := publicArticlesQuery(db, false).Find(&[]publicArticle{}).Statement.SQL.String()
	for _, required := range []string{"published=true", "published_at IS NOT NULL", "published_at <=", "deleted_at IS NULL"} {
		if !strings.Contains(articles, required) {
			t.Fatalf("Missing article gate %s: %s", required, articles)
		}
	}
}

func TestPublicFootballAggregateLegacyTeamTags(t *testing.T) {
	match := publicFixture{HomeID: 1, AwayID: 2, HomeName: "Vipers Sc", AwayName: "KITARA FC"}
	homeNote, awayNote, unassigned := "team:Vipers Sc", "team:KITARA FC", "team:unassigned"
	zone := "att-left"
	team := uint(2)
	stats := aggregatePublicEvents(match, []models.AnalysisEvent{{Type: "pass_completed", Notes: &homeNote, PitchZone: &zone}, {Type: "pass_failed", Notes: &awayNote}, {Type: "interception", TeamID: &team, Notes: &homeNote}, {Type: "shot", Notes: &unassigned}})
	if stats.Total != 4 || stats.Home.EventCount != 1 || stats.Away.EventCount != 2 || stats.Unassigned != 1 || stats.Home.CompletedPasses != 1 || stats.Away.FailedPasses != 1 || stats.Home.Zones[zone] != 1 || stats.ZoneTagged != 1 {
		t.Fatalf("Incorrect aggregate: %+v", stats)
	}
}

func TestHistoricalAcademyBonusPoints(t *testing.T) {
	teams := []publicStandingTeam{{ID: 1, Name: "Academy A"}, {ID: 2, Name: "Academy B"}}
	for _, tc := range []struct{ home, away, wantHome, wantAway int }{{3, 0, 4, 0}, {2, 0, 4, 0}, {1, 0, 3, 0}, {0, 0, 1, 1}, {0, 2, 0, 4}} {
		rows := calculatePublicStandingsWithRules(teams, []publicStandingResult{{HomeID: 1, AwayID: 2, HomeScore: tc.home, AwayScore: tc.away}}, 3, 1, 0, 2, 1)
		for _, row := range rows {
			want := tc.wantHome
			if row.ClubID == 2 {
				want = tc.wantAway
			}
			if row.Points != want {
				t.Fatalf("score %d-%d club %d: got %d want %d", tc.home, tc.away, row.ClubID, row.Points, want)
			}
		}
	}
}
