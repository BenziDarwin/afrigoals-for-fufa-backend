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
)

func TestProfessionalAppointmentsIntegration(t *testing.T) {
	tx := testdb.Academy(t)
	prior := database.DB
	database.DB = tx
	defer func() { database.DB = prior }()
	admin := models.User{Email: "official-admin@example.invalid", Password: "synthetic", Role: models.AfrigoalsAdmin}
	if err := tx.Create(&admin).Error; err != nil {
		t.Fatal(err)
	}
	var match models.Match
	if err := tx.First(&match).Error; err != nil {
		t.Fatal(err)
	}
	actor := admin
	app := fiber.New()
	api := app.Group("/api/v1", func(c *fiber.Ctx) error { c.Locals("user", actor); return c.Next() })
	registerAcademyRoutes(api)
	request := func(method, path, body string, status int) map[string]any {
		t.Helper()
		if err := tx.SavePoint("official_request").Error; err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		res, err := app.Test(r, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != status {
			t.Fatalf("%s %s got %d expected %d", method, path, res.StatusCode, status)
		}
		data := map[string]any{}
		if status < 400 {
			if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
				t.Fatal(err)
			}
		} else {
			tx.RollbackTo("official_request")
		}
		return data
	}
	registration := `{"name":"Synthetic Official","kind":"referee","classification":"Synthetic category","qualifications":"Synthetic qualification","status":"active","source":"Synthetic registration evidence"}`
	official := request("POST", "/professionals", registration, 201)
	person := uint(official["person_id"].(float64))
	request("POST", "/professionals", fmt.Sprintf(`{"person_id":%d,"kind":"assessor","status":"active","source":"Synthetic assessor evidence"}`, person), 201)
	path := fmt.Sprintf("/matches/%d/appointments", match.ID)
	request("POST", path, fmt.Sprintf(`{"person_id":%d,"role":"referee","source":"Synthetic appointment"}`, person), 201)
	request("POST", path, fmt.Sprintf(`{"person_id":%d,"role":"referee","source":"Duplicate"}`, person), 409)
	request("POST", path, fmt.Sprintf(`{"person_id":%d,"role":"head_coach","club_id":%d,"source":"No dated staff relationship"}`, person, match.HomeClubID), 400)
	coach := request("POST", "/professionals", `{"name":"Synthetic Coach","kind":"coach","status":"active","source":"Synthetic coach register"}`, 201)
	coachID := uint(coach["person_id"].(float64))
	day := match.Date.Format("2006-01-02")
	request("POST", fmt.Sprintf("/clubs/%d/staff-appointments", match.HomeClubID), fmt.Sprintf(`{"person_id":%d,"role":"head_coach","starts_on":"%s","ends_on":"%s","source":"Synthetic one-day appointment"}`, coachID, day, day), 201)
	request("POST", path, fmt.Sprintf(`{"person_id":%d,"role":"head_coach","club_id":%d,"source":"Synthetic historical staff snapshot"}`, coachID, match.HomeClubID), 201)
	data := request("GET", path, "", 200)
	if len(data["appointments"].([]any)) != 2 {
		t.Fatal("match did not preserve both official and coach")
	}
	// Ending the current relationship cannot rewrite the historical snapshot.
	if err := tx.Model(&models.StaffAppointment{}).Where("person_id=?", coachID).Update("ends_on", day).Error; err != nil {
		t.Fatal(err)
	}
	data = request("GET", path, "", 200)
	if len(data["appointments"].([]any)) != 2 {
		t.Fatal("staff history changed the recorded match")
	}
	actor = models.User{ID: 99999, Role: models.Scout}
	request("GET", path, "", 403)
	request("POST", "/professionals", registration, 403)
}
