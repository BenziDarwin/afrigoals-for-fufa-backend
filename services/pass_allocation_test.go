package services

import (
	"afrigoals.com/database"
	"afrigoals.com/internal/testdb"
	"afrigoals.com/models"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPassAllocationSelectionsPreserveLegacyFactsIntegration(t *testing.T) {
	tx := testdb.Academy(t)
	previous := database.DB
	database.DB = tx
	defer func() { database.DB = previous }()
	var match models.Match
	var admin models.User
	if err := tx.First(&match).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Where("role=?", models.AfrigoalsAdmin).First(&admin).Error; err != nil {
		t.Fatal(err)
	}
	passer := models.Player{Name: "Allocation passer", ClubID: match.HomeClubID}
	mate := models.Player{Name: "Allocation receiver", ClubID: match.HomeClubID}
	opponent := models.Player{Name: "Allocation opponent", ClubID: match.AwayClubID}
	for _, p := range []*models.Player{&passer, &mate, &opponent} {
		if err := tx.Create(p).Error; err != nil {
			t.Fatal(err)
		}
	}
	event := models.AnalysisEvent{MatchID: match.ID, Type: "pass", CreatedBy: admin.ID}
	if err := tx.Create(&event).Error; err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("user", admin); return c.Next() })
	app.Patch("/:match_id/events/:id", AllocatePassParticipants)
	call := func(receiver uint, team uint, outcome string, revision int, want int) {
		t.Helper()
		body := fmt.Sprintf(`{"team_id":%d,"player_id":%d,"receiver_player_id":%d,"receiver_team_id":%d,"outcome":"%s","expected_revision":%d}`, match.HomeClubID, passer.ID, receiver, team, outcome, revision)
		request := httptest.NewRequest("PATCH", fmt.Sprintf("/%d/events/%d", match.ID, event.ID), strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response, err := app.Test(request, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != want {
			raw, _ := io.ReadAll(response.Body)
			t.Fatalf("got %d want %d: %s", response.StatusCode, want, raw)
		}
	}
	call(opponent.ID, match.AwayClubID, "SUCCESSFUL", 0, 400)
	call(opponent.ID, match.HomeClubID, "UNSUCCESSFUL", 0, 400)
	call(opponent.ID, match.AwayClubID, "UNSUCCESSFUL", 0, 200)
	call(mate.ID, match.HomeClubID, "SUCCESSFUL", 0, 409)
	call(mate.ID, match.HomeClubID, "SUCCESSFUL", 1, 200)
	var saved models.AnalysisEvent
	if err := tx.Preload("Participants").First(&saved, event.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.ID != event.ID || saved.StructuredVersion != 0 || saved.VideoID != nil || saved.StartX != nil || saved.Revision != 2 || saved.Outcome == nil || *saved.Outcome != "SUCCESSFUL" {
		t.Fatalf("legacy facts or selections changed incorrectly: %+v", saved)
	}
	if len(saved.Participants) != 2 {
		t.Fatalf("participants duplicated: %+v", saved.Participants)
	}
	video := models.Video{MatchID: match.ID, Title: "Reception allocation test", URL: "/test.mp4", Provider: models.VideoProviderUpload}
	if err := tx.Create(&video).Error; err != nil {
		t.Fatal(err)
	}
	app.Post("/:match_id/events", SaveAnalysisEventRoute)
	body := fmt.Sprintf(`{"structured_version":1,"client_event_id":"20000000-0000-4000-8000-000000000001","type":"pass","video_id":%d,"team_id":%d,"player_id":%d,"secondary_player_id":%d,"timestamp_seconds":1,"period":1,"start_x":30,"start_y":40,"end_x":55,"end_y":40,"outcome":"UNSUCCESSFUL","participants":[{"player_id":%d,"role":"ACTOR"},{"player_id":%d,"role":"OPPONENT"}]}`, video.ID, match.HomeClubID, passer.ID, opponent.ID, passer.ID, opponent.ID)
	request := httptest.NewRequest("POST", fmt.Sprintf("/%d/events", match.ID), strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 201 {
		raw, _ := io.ReadAll(response.Body)
		t.Fatalf("opponent reception could not create confirmed failed pass: %d %s", response.StatusCode, raw)
	}
	var count int64
	tx.Model(&models.AnalysisEventRevision{}).Where("original_event_id=?", event.ID).Count(&count)
	if count != 2 {
		t.Fatalf("expected two audited allocations, got %d", count)
	}
}
