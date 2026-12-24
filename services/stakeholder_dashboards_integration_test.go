package services

import (
	"afrigoals.com/database"
	"afrigoals.com/internal/testdb"
	"afrigoals.com/models"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublishedDashboardIsolationIntegration(t *testing.T) {
	tx := testdb.Academy(t)
	prior := database.DB
	database.DB = tx
	defer func() { database.DB = prior }()
	var admin models.User
	var match models.Match
	if err := tx.Where("role=?", models.AfrigoalsAdmin).First(&admin).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.First(&match).Error; err != nil {
		t.Fatal(err)
	}
	fan := models.User{Email: "dashboard-fan@example.invalid", FullName: "Synthetic Fan", Password: "synthetic", Role: models.Fan}
	journalist := models.User{Email: "dashboard-media@example.invalid", FullName: "Synthetic Journalist", Password: "synthetic", Role: models.Media}
	for _, user := range []*models.User{&fan, &journalist} {
		if err := tx.Create(user).Error; err != nil {
			t.Fatal(err)
		}
	}
	actor := admin
	app := fiber.New()
	api := app.Group("/api/v1", func(c *fiber.Ctx) error { c.Locals("user", actor); return c.Next() })
	api.Put("/matches/:match_id/publication", PublishMatchBrief)
	api.Get("/dashboards/:audience", StakeholderDashboard)
	api.Get("/media/matches/:match_id/brief", DownloadMediaBrief)
	call := func(method, path, body string, status int) map[string]any {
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
		result := map[string]any{}
		if status < 400 {
			if strings.Contains(response.Header.Get("Content-Type"), "application/json") {
				if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
					t.Fatal(err)
				}
			}
		}
		return result
	}
	path := fmt.Sprintf("/matches/%d/publication", match.ID)
	brief := `{"headline":"Synthetic approved match","summary":"Explicit public summary","media_notes":"Approved journalist notes"}`
	actor = fan
	call("PUT", path, brief, 403)
	call("GET", "/dashboards/media", "", 403)
	public := call("GET", "/dashboards/fan", "", 200)
	if len(public["matches"].([]any)) != 0 {
		t.Fatal("unpublished match leaked")
	}
	actor = admin
	call("PUT", path, brief, 409)
	if err := tx.Model(&match).Updates(map[string]any{"score_home": 1, "score_away": 1}).Error; err != nil {
		t.Fatal(err)
	}
	review := models.MatchReportReview{MatchID: match.ID, Status: models.ReportReviewApproved}
	if err := tx.Create(&review).Error; err != nil {
		t.Fatal(err)
	}
	call("PUT", path, brief, 200)
	actor = fan
	public = call("GET", "/dashboards/fan", "", 200)
	if len(public["matches"].([]any)) != 1 {
		t.Fatal("approved brief missing")
	}
	row := public["matches"].([]any)[0].(map[string]any)
	for _, field := range []string{"media_notes", "date_of_birth", "recommendations", "guardian", "players"} {
		if _, exists := row[field]; exists {
			t.Fatalf("private/media field %s leaked into fan projection", field)
		}
	}
	actor = journalist
	media := call("GET", "/dashboards/media", "", 200)
	if media["matches"].([]any)[0].(map[string]any)["media_notes"] != "Approved journalist notes" {
		t.Fatal("journalist brief missing approved notes")
	}
	call("GET", fmt.Sprintf("/media/matches/%d/brief", match.ID), "", 200)
	actor = admin
	call("PUT", path, `{"withdraw":true}`, 200)
	actor = journalist
	call("GET", fmt.Sprintf("/media/matches/%d/brief", match.ID), "", 404)
}
