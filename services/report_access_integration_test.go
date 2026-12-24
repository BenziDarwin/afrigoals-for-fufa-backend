package services

import (
	"afrigoals.com/database"
	"afrigoals.com/internal/testdb"
	"afrigoals.com/models"
	"encoding/json"
	"github.com/gofiber/fiber/v2"
	"net/http/httptest"
	"testing"
	"time"
)

func TestScopedReportRecipientsIntegration(t *testing.T) {
	tx := testdb.Academy(t)
	prior := database.DB
	database.DB = tx
	defer func() { database.DB = prior }()
	var match models.Match
	var admin models.User
	if err := tx.First(&match).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Where("role=?", models.AfrigoalsAdmin).First(&admin).Error; err != nil {
		t.Fatal(err)
	}
	coach := models.User{Email: "recipient-coach@example.invalid", Password: "synthetic", Role: models.Coach}
	analyst := models.User{Email: "recipient-analyst@example.invalid", Password: "synthetic", Role: models.DataAnalyst}
	for _, u := range []*models.User{&coach, &analyst} {
		if err := tx.Create(u).Error; err != nil {
			t.Fatal(err)
		}
	}
	grant := models.RoleGrant{UserID: coach.ID, Role: models.Coach, ClubID: &match.HomeClubID, StartsAt: time.Now().Add(-time.Hour), GrantedBy: admin.ID, Source: "administrator"}
	if err := tx.Create(&grant).Error; err != nil {
		t.Fatal(err)
	}
	report := models.TeamMatchReport{MatchID: match.ID, ClubID: match.HomeClubID, Status: models.ReportReviewDraft, Snapshot: models.JSONB{}, AuthoredBy: admin.ID}
	if err := tx.Create(&report).Error; err != nil {
		t.Fatal(err)
	}
	if canViewMatchPerformance(&coach, &match) || canReadDistributedTeamMatchReport(&coach, match.HomeClubID, match.ID) {
		t.Fatal("coach received an unpublished report")
	}
	if err := tx.Model(&report).Update("status", models.ReportReviewDistributed).Error; err != nil {
		t.Fatal(err)
	}
	if !canViewMatchPerformance(&coach, &match) || !canReadDistributedTeamMatchReport(&coach, match.HomeClubID, match.ID) {
		t.Fatal("coach cannot read the distributed own-team report")
	}
	if canReadDistributedTeamMatchReport(&coach, match.AwayClubID, match.ID) {
		t.Fatal("opponent report leaked to coach")
	}
	if canViewMatchPerformance(&analyst, &match) || canReadDistributedTeamMatchReport(&analyst, match.HomeClubID, match.ID) {
		t.Fatal("unassigned analyst received a report")
	}
	assigned := models.RoleGrant{UserID: analyst.ID, Role: models.DataAnalyst, MatchID: &match.ID, StartsAt: time.Now().Add(-time.Hour), GrantedBy: admin.ID, Source: "administrator"}
	if err := tx.Create(&assigned).Error; err != nil {
		t.Fatal(err)
	}
	if !canViewMatchPerformance(&analyst, &match) || !canReadDistributedTeamMatchReport(&analyst, match.AwayClubID, match.ID) {
		t.Fatal("assigned analyst lost authoring access")
	}
	opponent := models.TeamMatchReport{MatchID: match.ID, ClubID: match.AwayClubID, Status: models.ReportReviewDistributed, Recommendations: "Opponent private coaching guidance", Snapshot: models.JSONB{}, AuthoredBy: admin.ID}
	if err := tx.Create(&opponent).Error; err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	app.Get("/coach", func(c *fiber.Ctx) error { c.Locals("user", coach); return CoachDashboard(c) })
	response, err := app.Test(httptest.NewRequest("GET", "/coach", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var dashboard struct {
		Teams []struct {
			ID uint `json:"id"`
		} `json:"teams"`
		Reports []struct {
			ClubID          uint   `json:"club_id"`
			Recommendations string `json:"recommendations"`
		} `json:"reports"`
	}
	if err := json.NewDecoder(response.Body).Decode(&dashboard); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 || len(dashboard.Teams) != 1 || dashboard.Teams[0].ID != match.HomeClubID || len(dashboard.Reports) != 1 || dashboard.Reports[0].ClubID != match.HomeClubID {
		t.Fatal("coach dashboard crossed its team scope")
	}
}
