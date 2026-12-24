package routes

import (
	"afrigoals.com/database"
	"afrigoals.com/internal/testdb"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestScopedGrantIntegration(t *testing.T) {
	tx := testdb.Academy(t)
	prior := database.DB
	database.DB = tx
	defer func() { database.DB = prior }()
	admin := models.User{Email: "grant-admin@example.invalid", Password: "synthetic", Role: models.AfrigoalsAdmin}
	coach := models.User{Email: "grant-coach@example.invalid", Password: "synthetic", Role: models.Coach}
	for _, user := range []*models.User{&admin, &coach} {
		if err := tx.Create(user).Error; err != nil {
			t.Fatal(err)
		}
	}
	club := models.Club{Name: "Synthetic Grant Squad", Country: "Uganda", TeamType: "club"}
	other := models.Club{Name: "Synthetic Other Squad", Country: "Uganda", TeamType: "club"}
	for _, team := range []*models.Club{&club, &other} {
		if err := tx.Create(team).Error; err != nil {
			t.Fatal(err)
		}
	}
	if middleware.CanReadClub(&coach, club.ID) {
		t.Fatal("self-selected professional role granted access")
	}
	actor := admin
	app := fiber.New()
	api := app.Group("/api/v1", func(c *fiber.Ctx) error { c.Locals("user", actor); return c.Next() })
	registerAcademyRoutes(api)
	request := func(method, path, body string, status int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		response, err := app.Test(req, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != status {
			t.Fatalf("%s %s got %d expected %d", method, path, response.StatusCode, status)
		}
		data := map[string]any{}
		if status == 201 || status == 200 {
			if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
				t.Fatal(err)
			}
		}
		return data
	}
	body := fmt.Sprintf(`{"user_id":%d,"role":"coach","club_id":%d,"purpose":"Synthetic approved appointment"}`, coach.ID, club.ID)
	actor = coach
	request("POST", "/role-grants", body, 403)
	actor = admin
	request("POST", "/role-grants", fmt.Sprintf(`{"user_id":%d,"role":"coach","purpose":"Missing scope"}`, coach.ID), 400)
	data := request("POST", "/role-grants", body, 201)
	id := uint(data["id"].(float64))
	if !middleware.CanReadClub(&coach, club.ID) || middleware.CanReadClub(&coach, other.ID) || middleware.CanManageClub(&coach, club.ID) {
		t.Fatal("coach grant escaped its read scope")
	}
	actor = coach
	request("GET", fmt.Sprintf("/users/%d/role-grants", admin.ID), "", 403)
	actor = admin
	request("DELETE", fmt.Sprintf("/role-grants/%d", id), `{"purpose":"Synthetic appointment ended"}`, 204)
	if middleware.CanReadClub(&coach, club.ID) {
		t.Fatal("revoked grant retained access")
	}
	expired := models.RoleGrant{UserID: coach.ID, Role: models.Coach, ClubID: &club.ID, StartsAt: time.Now().Add(-2 * time.Hour), EndsAt: func() *time.Time { v := time.Now().Add(-time.Hour); return &v }(), GrantedBy: admin.ID, Source: "administrator"}
	if err := tx.Create(&expired).Error; err != nil {
		t.Fatal(err)
	}
	if middleware.CanReadClub(&coach, club.ID) {
		t.Fatal("expired grant retained access")
	}
	var audits int64
	tx.Model(&models.AccessAudit{}).Where("actor_id=?", admin.ID).Count(&audits)
	if audits != 2 {
		t.Fatalf("expected atomic grant/revoke audit entries, got %d", audits)
	}
	var match models.Match
	if err := tx.First(&match).Error; err != nil {
		t.Fatal(err)
	}
	workspace := api.Group("/analyst-matches/:match_id", middleware.MatchWorkspaceAccess())
	workspace.Get("/videos", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"visible": true}) })
	workspace.Get("/performance-report", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"visible": true}) })
	analyst := models.User{Email: "assigned-analyst@example.invalid", Password: "synthetic", Role: models.DataAnalyst}
	if err := tx.Create(&analyst).Error; err != nil {
		t.Fatal(err)
	}
	actor = analyst
	workspacePath := fmt.Sprintf("/analyst-matches/%d", match.ID)
	request("GET", workspacePath+"/videos", "", 403)
	assignment := models.RoleGrant{UserID: analyst.ID, Role: models.DataAnalyst, MatchID: &match.ID, StartsAt: time.Now().Add(-time.Hour), GrantedBy: admin.ID, Source: "administrator"}
	if err := tx.Create(&assignment).Error; err != nil {
		t.Fatal(err)
	}
	request("GET", workspacePath+"/videos", "", 200)
	actor = coach
	teamRead := models.RoleGrant{UserID: coach.ID, Role: models.Coach, ClubID: &match.HomeClubID, StartsAt: time.Now().Add(-time.Hour), GrantedBy: admin.ID, Source: "administrator"}
	if err := tx.Create(&teamRead).Error; err != nil {
		t.Fatal(err)
	}
	request("GET", workspacePath+"/performance-report", "", 200)
	request("GET", workspacePath+"/videos", "", 403)
}
