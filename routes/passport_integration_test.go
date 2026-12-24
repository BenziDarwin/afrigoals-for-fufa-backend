package routes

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
	"time"
)

func TestPrivatePassportIntegration(t *testing.T) {
	tx := testdb.Academy(t)
	prior := database.DB
	database.DB = tx
	defer func() { database.DB = prior }()
	var player models.Player
	if err := tx.Where("name=?", "Synthetic Legacy Player").First(&player).Error; err != nil {
		if err := tx.First(&player).Error; err != nil {
			t.Fatal(err)
		}
	}
	oldUUID, oldClub := player.UUID, player.ClubID
	admin := models.User{Email: "passport-admin@example.invalid", Password: "synthetic", Role: models.AfrigoalsAdmin}
	scout := models.User{Email: "passport-scout@example.invalid", Password: "synthetic", Role: models.Scout}
	for _, u := range []*models.User{&admin, &scout} {
		if err := tx.Create(u).Error; err != nil {
			t.Fatal(err)
		}
	}
	actor := admin
	app := fiber.New()
	api := app.Group("/api/v1", func(c *fiber.Ctx) error { c.Locals("user", actor); return c.Next() })
	registerAcademyRoutes(api)
	path := fmt.Sprintf("/api/v1/players/%d", player.ID)
	request := func(method, suffix, body string, status int) map[string]any {
		t.Helper()
		r := httptest.NewRequest(method, path+suffix, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		response, err := app.Test(r, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != status {
			t.Fatalf("%s %s got %d want %d", method, suffix, response.StatusCode, status)
		}
		data := map[string]any{}
		if status < 400 {
			if response.Header.Get("Cache-Control") != "private, no-store" {
				t.Fatal("private passport cache policy missing")
			}
			if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
				t.Fatal(err)
			}
		}
		return data
	}
	actor = scout
	request("GET", "/private-passport", "", 403)
	request("POST", "/education", `{}`, 403)
	actor = admin
	request("PUT", "/private-passport", `{"registered_name":"Synthetic Passport Name","height_cm":170}`, 400)
	request("PUT", "/private-passport", `{"registered_name":"Synthetic Passport Name","preferred_foot":"left","height_cm":170,"weight_kg":60,"measured_on":"2026-01-01","verification_status":"verified"}`, 200)
	education := `{"institution":"Synthetic Independent School","country_code":"UG","level":"Secondary","starts_on":"2025-01-01","source":"Synthetic registrar record"}`
	request("POST", "/education", education, 201)
	request("POST", "/education", strings.Replace(education, `"2025-01-01"`, `"invalid"`, 1), 400)
	request("POST", "/honours", `{"title":"Synthetic Team Award","awarded_on":"2025-06-01","source":"Synthetic approved result"}`, 201)
	data := request("GET", "/private-passport", "", 200)
	if len(data["education"].([]any)) != 1 || len(data["honours"].([]any)) != 1 {
		t.Fatal("passport history did not persist")
	}
	if data["profile"].(map[string]any)["verification_status"] != "unverified" {
		t.Fatal("client self-verified an identity")
	}
	if err := tx.First(&player, player.ID).Error; err != nil || player.UUID != oldUUID || player.ClubID != oldClub {
		t.Fatal("school or passport edit changed permanent identity or club")
	}
	var count int64
	tx.Model(&models.AccessAudit{}).Where("resource_id=? AND resource_type='player_passport'", player.ID).Count(&count)
	if count != 4 {
		t.Fatalf("missing private access audit: %d", count)
	}
	// A guardian requires both a scoped approval and a verified live relationship.
	guardian := models.User{Email: "passport-guardian@example.invalid", Password: "synthetic", Role: models.Guardian}
	if err := tx.Create(&guardian).Error; err != nil {
		t.Fatal(err)
	}
	person := models.Person{FullName: "Synthetic Ward"}
	if err := tx.Create(&person).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Model(&player).Update("person_id", person.ID).Error; err != nil {
		t.Fatal(err)
	}
	grant := models.RoleGrant{UserID: guardian.ID, Role: models.Guardian, PersonID: &person.ID, StartsAt: time.Now().Add(-time.Hour), GrantedBy: admin.ID, Source: "administrator"}
	if err := tx.Create(&grant).Error; err != nil {
		t.Fatal(err)
	}
	actor = guardian
	request("GET", "/private-passport", "", 403)
	now := time.Now().UTC()
	relationship := models.SafeguardingRelationship{PersonID: person.ID, RelatedPersonID: *guardian.PersonID, Kind: "guardian", StartsAt: now.Add(-time.Hour), VerificationStatus: "verified", AdultAuthorityVerified: true, EvidenceKey: "private/synthetic-evidence", VerifiedBy: &admin.ID, VerifiedAt: &now, CreatedBy: admin.ID}
	if err := tx.Create(&relationship).Error; err != nil {
		t.Fatal(err)
	}
	request("GET", "/private-passport", "", 200)
	request("PUT", "/private-passport", `{"registered_name":"Unauthorised change"}`, 403)
}
