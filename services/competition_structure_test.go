package services

import (
	"afrigoals.com/models"
	"github.com/gofiber/fiber/v2"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompetitionSlotValidation(t *testing.T) {
	score := 1
	m := models.Match{HomeClubID: 10, AwayClubID: 20, ScoreHome: &score, ScoreAway: &score}
	base := competitionFixtureSlot{Stage: "knockout", RoundNumber: 1, BracketSlot: 1}
	if err := validateFixtureSlot(base, "knockout", m); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name   string
		change func(*competitionFixtureSlot)
		format string
	}{
		{"wrong stage", func(s *competitionFixtureSlot) { s.Stage = "league" }, "knockout"},
		{"missing group", func(s *competitionFixtureSlot) { s.Stage = "group" }, "groups_knockout"},
		{"foreign winner", func(s *competitionFixtureSlot) { id := uint(99); s.WinnerClubID = &id }, "knockout"},
		{"invalid round", func(s *competitionFixtureSlot) { s.RoundNumber = 0 }, "knockout"},
		{"group in knockout", func(s *competitionFixtureSlot) { s.GroupName = "A" }, "knockout"},
	} {
		t.Run(test.name, func(t *testing.T) {
			s := base
			test.change(&s)
			if validateFixtureSlot(s, test.format, m) == nil {
				t.Fatal("expected rejection")
			}
		})
	}
	winner := uint(10)
	base.WinnerClubID = &winner
	if validateFixtureSlot(base, "knockout", m) != nil {
		t.Fatal("draw can have explicitly confirmed penalty winner")
	}
	m.ScoreHome = nil
	if validateFixtureSlot(base, "knockout", m) == nil {
		t.Fatal("cannot advance unfinished match")
	}
}

func TestCompetitionSettingsOwnershipAndValidation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		own     uint
		payload string
		want    int
	}{{"other league", 1, `{"competition_format":"knockout","competition_type":"academy"}`, 403}, {"invalid format", 6, `{"competition_format":"invalid"}`, 400}, {"invalid category", 6, `{"competition_format":"league","competition_type":"invalid"}`, 400}} {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New()
			app.Use(func(c *fiber.Ctx) error {
				c.Locals("user", models.User{Role: models.LeagueAdmin, LeagueID: &tc.own})
				return c.Next()
			})
			app.Put("/leagues/:league_id/settings", SetCompetitionFormat)
			req := httptest.NewRequest("PUT", "/leagues/6/settings", strings.NewReader(tc.payload))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.want {
				t.Fatalf("got %d want %d", resp.StatusCode, tc.want)
			}
		})
	}
}
