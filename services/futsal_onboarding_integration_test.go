package services

import (
	"afrigoals.com/database"
	"afrigoals.com/middleware"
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

func TestFutsalOnboardingRollback(t *testing.T) {
	if os.Getenv("AFRIGOALS_FUTSAL_VERIFY") != "1" {
		t.Skip("Opt-in rollback-only verification")
	}
	env, err := godotenv.Read("../.env")
	if err != nil {
		t.Fatal("Database settings unavailable")
	}
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: env["DATABASE_URL"], PreferSimpleProtocol: true}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("Cannot connect")
	}
	pool, _ := db.DB()
	defer pool.Close()
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	previous := database.DB
	database.DB = tx
	defer func() { database.DB = previous }()
	t.Setenv("JWT_SECRET_KEY", "futsal-onboarding-isolated-test-secret-1234567890")
	suffix := fmt.Sprint(time.Now().UnixNano())
	var admin models.User
	if err := tx.Where("role=?", models.AfrigoalsAdmin).First(&admin).Error; err != nil {
		t.Fatal("Missing audit actor")
	}
	own := models.League{Name: "Signup rollback " + suffix, Country: "Uganda", Discipline: "futsal", CompetitionType: "club", SignupEnabled: true}
	foreign := models.League{Name: "Foreign rollback " + suffix, Country: "Uganda", Discipline: "football", CompetitionType: "club", SignupEnabled: true}
	if err := tx.Create(&own).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Create(&foreign).Error; err != nil {
		t.Fatal(err)
	}
	actor := models.User{ID: admin.ID, Role: models.LeagueAdmin, LeagueID: &own.ID}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("user", actor); return c.Next() })
	app.Post("/clubs", CreateClub)
	app.Post("/register", RegisterUser)
	app.Post("/login", LoginUser)
	app.Get("/catalog", RegistrationCatalog)
	app.Get("/teams/:league_id", RegistrationTeams)
	app.Post("/league/access-requests/:request_id/review", ReviewAccountAccessRequest)
	app.Get("/league/access-requests", ListAccountAccessRequests)
	send := func(method, path string, payload any, want int) map[string]any {
		t.Helper()
		body, _ := json.Marshal(payload)
		request := httptest.NewRequest(method, path, strings.NewReader(string(body)))
		request.Header.Set("Content-Type", "application/json")
		response, err := app.Test(request, 30000)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != want {
			t.Fatalf("%s %s: expected %d, received %d", method, path, want, response.StatusCode)
		}
		var data map[string]any
		_ = json.NewDecoder(response.Body).Decode(&data)
		return data
	}
	send("POST", "/clubs", map[string]any{"name": "New Futsal Team " + suffix, "country": "Uganda"}, 201)
	var team models.Club
	if err := tx.Where("name=?", "New Futsal Team "+suffix).First(&team).Error; err != nil {
		t.Fatal(err)
	}
	if team.Discipline != "futsal" {
		t.Fatal("team did not inherit manager competition discipline")
	}
	var membership int64
	tx.Table("club_leagues").Where("club_id=? AND league_id=?", team.ID, own.ID).Count(&membership)
	if membership != 1 {
		t.Fatal("new team not joined to manager's league")
	}
	send("POST", "/clubs", map[string]any{"name": "Forbidden " + suffix, "league_ids": []uint{foreign.ID}, "discipline": "football"}, 403)
	catalog := send("GET", "/catalog?discipline=futsal", nil, 200)
	for _, raw := range catalog["competitions"].([]any) {
		item := raw.(map[string]any)
		if item["discipline"] != "futsal" {
			t.Fatal("football competition leaked into futsal signup")
		}
	}
	teams := send("GET", fmt.Sprintf("/teams/%d", own.ID), nil, 200)
	if len(teams["teams"].([]any)) != 1 {
		t.Fatal("registration team selection mixed competitions")
	}
	body := map[string]any{"email": "signup-" + suffix + "@example.invalid", "full_name": "Signup Test", "password": "testpass123", "role": "club_manager", "discipline": "futsal", "competition_type": "club", "country": "Uganda", "league_id": own.ID, "club_id": team.ID}
	countryCatalog := send("GET", "/catalog?country=Uganda&discipline=futsal", nil, 200)
	for _, raw := range countryCatalog["competitions"].([]any) {
		if raw.(map[string]any)["country"] != "Uganda" {
			t.Fatal("foreign competition leaked into country selection")
		}
	}
	if len(send("GET", "/catalog?country=UnlistedCountry", nil, 200)["competitions"].([]any)) != 0 {
		t.Fatal("country filter ignored")
	}
	wrongCountry := map[string]any{}
	for k, v := range body {
		wrongCountry[k] = v
	}
	wrongCountry["country"] = "Kenya"
	send("POST", "/register", wrongCountry, 400)
	response := send("POST", "/register", body, 201)
	data := response["data"].(map[string]any)
	userData := data["user"].(map[string]any)
	if userData["role"] != "fan" {
		t.Fatal("signup granted unapproved manager authority")
	}
	var user models.User
	tx.Where("email=?", body["email"]).First(&user)
	if middleware.CanManageClub(&user, team.ID) {
		t.Fatal("pending user can manage team")
	}
	bad := map[string]any{}
	for k, v := range body {
		bad[k] = v
	}
	bad["email"] = "wrong-" + suffix + "@example.invalid"
	bad["discipline"] = "football"
	send("POST", "/register", bad, 400)
	var request models.AccountAccessRequest
	if err := tx.Where("user_id=?", user.ID).First(&request).Error; err != nil {
		t.Fatal(err)
	}
	actor.LeagueID = &foreign.ID
	send("POST", fmt.Sprintf("/league/access-requests/%d/review", request.ID), map[string]any{"decision": "approved", "notes": "Foreign scope test"}, 403)
	actor.LeagueID = &own.ID
	send("POST", fmt.Sprintf("/league/access-requests/%d/review", request.ID), map[string]any{"decision": "approved", "notes": "Verified test team manager"}, 200)
	tx.Preload("League").Preload("Club").First(&user, user.ID)
	if user.Role != models.ClubManager || !middleware.CanManageClub(&user, team.ID) {
		t.Fatal("approved manager not assigned to exact team")
	}
	login := send("POST", "/login", map[string]any{"email": body["email"], "password": "testpass123"}, 200)
	signedIn := login["user"].(map[string]any)
	if signedIn["role"] != "club_manager" || signedIn["dashboard_scope"].(map[string]any)["discipline"] != "futsal" {
		t.Fatal("login routed approved futsal manager incorrectly")
	}
	scope := dashboardScope(user)
	if scope["discipline"] != "futsal" || scope["team_name"] != team.Name {
		t.Fatal("dashboard context mixed disciplines or teams")
	}
	body["email"] = "owner-" + suffix + "@example.invalid"
	body["role"] = "league"
	delete(body, "club_id")
	send("POST", "/register", body, 201)
	var owner models.User
	tx.Where("email=?", body["email"]).First(&owner)
	var ownerRequest models.AccountAccessRequest
	tx.Where("user_id=?", owner.ID).First(&ownerRequest)
	send("POST", fmt.Sprintf("/league/access-requests/%d/review", ownerRequest.ID), map[string]any{"decision": "approved", "notes": "Must require platform admin"}, 403)
}
