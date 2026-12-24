package services

import (
	"afrigoals.com/database"
	"afrigoals.com/internal/testdb"
	"afrigoals.com/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStructuredPassCorrectionsIntegration(t *testing.T) {
	tx := testdb.Academy(t)
	old := database.DB
	database.DB = tx
	defer func() { database.DB = old }()
	var match models.Match
	var admin models.User
	if err := tx.First(&match).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Where("role=?", models.AfrigoalsAdmin).First(&admin).Error; err != nil {
		t.Fatal(err)
	}
	actor := models.Player{Name: "Synthetic Passer", ClubID: match.HomeClubID, Position: "Midfielder", Nationality: "Uganda"}
	receiver := models.Player{Name: "Synthetic Receiver", ClubID: match.HomeClubID, Position: "Forward", Nationality: "Uganda"}
	opponent := models.Player{Name: "Synthetic Opponent", ClubID: match.AwayClubID, Position: "Defender", Nationality: "Uganda"}
	for _, player := range []*models.Player{&actor, &receiver, &opponent} {
		if err := tx.Create(player).Error; err != nil {
			t.Fatal(err)
		}
	}
	video := models.Video{MatchID: match.ID, Title: "Synthetic Video", URL: "/synthetic.mp4", Provider: models.VideoProviderUpload}
	if err := tx.Create(&video).Error; err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("user", admin); return c.Next() })
	app.Post("/:match_id/analysis-events", SaveAnalysisEventRoute)
	app.Put("/:match_id/analysis-events/:id", SaveAnalysisEventRoute)
	app.Get("/:match_id/team-behaviour", GetTeamBehaviour)
	app.Get("/:match_id/analysis-events/:id/clip", GetAutomaticEvidence)
	app.Post("/:match_id/analysis-events/:id/regenerate-clip", RegenerateAutomaticEvidence)
	app.Get("/:match_id/analysis-events/:id/revisions", ListAnalysisEventRevisions)
	app.Delete("/:match_id/analysis-events/:id", DeleteAnalysisEvent)
	call := func(method, path, body string, status int) map[string]any {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response, err := app.Test(request, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		var result map[string]any
		if strings.Contains(response.Header.Get("Content-Type"), "application/json") {
			if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
				t.Fatal(err)
			}
		}
		if response.StatusCode != status {
			t.Fatalf("%s %s got %d expected %d: %+v", method, path, response.StatusCode, status, result)
		}
		return result
	}
	path := fmt.Sprintf("/%d/analysis-events", match.ID)
	body := fmt.Sprintf(`{"client_event_id":"11000000-0000-4000-8000-000000000001","structured_version":1,"video_id":%d,"type":"pass","team_id":%d,"player_id":%d,"receiver_player_id":%d,"timestamp_seconds":2058.427,"period":1,"start_x":10,"start_y":50,"end_x":80,"end_y":50,"attacking_direction":"LEFT_TO_RIGHT","outcome":"SUCCESSFUL"}`, video.ID, match.HomeClubID, actor.ID, receiver.ID)
	result := call("POST", path, body, 201)["data"].(map[string]any)
	event := result["event"].(map[string]any)
	id := uint(event["id"].(float64))
	eventPath := fmt.Sprintf("%s/%d", path, id)
	if event["timestamp_seconds"] != 2058.427 || event["source"] != "ANALYST" || len(event["participants"].([]any)) != 2 {
		t.Fatalf("pass facts or provenance were lost: %+v", event)
	}
	if result["geometry"].(map[string]any)["progressive_pass"] != true {
		t.Fatal("derived geometry missing")
	}
	if event["possession_id"] == nil || event["sequence_id"] == nil {
		t.Fatal("saved event was not linked to its persisted phase")
	}
	if err := tx.Exec("UPDATE analysis_events SET created_at=now()-interval '1 day' WHERE id=?", id).Error; err != nil {
		t.Fatal(err)
	}
	retry := call("POST", path, body, 200)["data"].(map[string]any)["event"].(map[string]any)
	if retry["id"] != event["id"] {
		t.Fatal("retry created duplicate event")
	}
	call("POST", path, strings.Replace(body, `"end_x":80`, `"end_x":85`, 1), 409)
	// Legacy no-key clients still receive football validation on independent actions.
	body = strings.Replace(body, `"client_event_id":"11000000-0000-4000-8000-000000000001",`, "", 1)
	clip := call("GET", eventPath+"/clip", "", 200)["data"].(map[string]any)
	if clip["status"] != "QUEUED" {
		t.Fatalf("missing durable evidence job: %+v", clip)
	}
	cutter := cutAutomaticEvidence
	defer func() { cutAutomaticEvidence = cutter }()
	cutAutomaticEvidence = func(context.Context, string, string, int, int) (string, string, error) {
		return "", "", errors.New("synthetic cutter failure")
	}
	jobID := uint(clip["id"].(float64))
	for attempt := 1; attempt <= 3; attempt++ {
		if err := tx.Exec("UPDATE evidence_jobs SET available_at=now() WHERE id=?", jobID).Error; err != nil {
			t.Fatal(err)
		}
		if err := processEvidenceJob(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	failed := call("GET", eventPath+"/clip", "", 200)["data"].(map[string]any)
	if failed["status"] != "FAILED" || failed["attempts"] != float64(3) {
		t.Fatalf("retry limit not retained: %+v", failed)
	}
	call("POST", eventPath+"/regenerate-clip", "", 202)
	cutAutomaticEvidence = func(context.Context, string, string, int, int) (string, string, error) {
		return "synthetic/evidence.mp4", "/synthetic-evidence.mp4", nil
	}
	tx.Exec("UPDATE evidence_jobs SET available_at=now() WHERE id=?", jobID)
	if err := processEvidenceJob(context.Background()); err != nil {
		t.Fatal(err)
	}
	ready := call("GET", eventPath+"/clip", "", 200)["data"].(map[string]any)
	if ready["status"] != "READY" || ready["file_url"] != "/synthetic-evidence.mp4" {
		t.Fatalf("completed evidence missing: %+v", ready)
	}
	loaded := call("GET", fmt.Sprintf("/%d/team-behaviour", match.ID), "", 200)["data"].(map[string]any)
	if len(loaded["events"].([]any)) != 1 {
		t.Fatal("persisted capture could not be reloaded")
	}
	admin.Role = models.Fan
	call("POST", path, body, 403)
	admin.Role = models.AfrigoalsAdmin
	wrong := strings.Replace(body, fmt.Sprintf(`"receiver_player_id":%d`, receiver.ID), fmt.Sprintf(`"receiver_player_id":%d`, opponent.ID), 1)
	call("POST", path, wrong, 400)
	call("PUT", eventPath, `{"end_x":60,"expected_revision":1,"correction_reason":"Synthetic endpoint correction"}`, 200)
	history := call("GET", eventPath+"/revisions", "", 200)["data"].(map[string]any)["revisions"].([]any)
	if len(history) != 2 {
		t.Fatal("correction history missing")
	}
	correction := history[0].(map[string]any)
	if correction["before_snapshot"].(map[string]any)["end_x"] != float64(80) || correction["after_snapshot"].(map[string]any)["end_x"] != float64(60) {
		t.Fatal("before/after snapshots were mutated together")
	}
	call("PUT", eventPath, `{"end_x":90,"expected_revision":1}`, 409)
	call("PUT", eventPath, `{"player_id":null,"expected_revision":2}`, 200)
	var updated models.AnalysisEvent
	if err := tx.Preload("Participants").First(&updated, id).Error; err != nil {
		t.Fatal(err)
	}
	if updated.PlayerID != nil || updated.PlayerName != nil {
		t.Fatal("actor unassignment failed")
	}
	for _, participant := range updated.Participants {
		if participant.Role == "ACTOR" {
			t.Fatal("unassigned actor remained in participants")
		}
	}
	call("POST", path, strings.Replace(body, `"end_x":80`, `"end_x":101`, 1), 400)
	call("POST", path, strings.Replace(body, `"timestamp_seconds":2058.427`, `"timestamp_seconds":-1`, 1), 400)
	call("DELETE", eventPath, "", 200)
	history = call("GET", eventPath+"/revisions", "", 200)["data"].(map[string]any)["revisions"].([]any)
	if len(history) != 4 || history[0].(map[string]any)["action"] != "DELETE" || history[0].(map[string]any)["event_id"] != nil {
		t.Fatal("deletion did not retain its correction evidence")
	}
}
