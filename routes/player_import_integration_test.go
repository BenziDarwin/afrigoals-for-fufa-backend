package routes

import (
	"afrigoals.com/database"
	"afrigoals.com/internal/testdb"
	"afrigoals.com/models"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"mime/multipart"
	"net/http/httptest"
	"testing"
)

func TestPlayerImportIntegration(t *testing.T) {
	tx := testdb.Academy(t)
	prior := database.DB
	database.DB = tx
	defer func() { database.DB = prior }()
	var admin models.User
	var club models.Club
	if err := tx.Where("role=?", models.AfrigoalsAdmin).First(&admin).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.First(&club).Error; err != nil {
		t.Fatal(err)
	}
	actor := admin
	app := fiber.New()
	api := app.Group("/api/v1", func(c *fiber.Ctx) error { c.Locals("user", actor); return c.Next() })
	registerAcademyRoutes(api)
	contents := "name,country_code,date_of_birth,position,jersey_number,federation_reference,source\nSynthetic Imported Player,UG,2008-01-01,Midfielder,89,SYNTH-REG-001,Synthetic register\n"
	request := func(file string, commit bool, hash string, status int) map[string]any {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		stream, err := form.CreateFormFile("file", "synthetic.csv")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = stream.Write([]byte(file))
		if commit {
			_ = form.WriteField("commit", "true")
		}
		_ = form.WriteField("preview_hash", hash)
		_ = form.Close()
		r := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/clubs/%d/player-import", club.ID), &body)
		r.Header.Set("Content-Type", form.FormDataContentType())
		response, err := app.Test(r, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != status {
			t.Fatalf("import got %d expected %d", response.StatusCode, status)
		}
		result := map[string]any{}
		if status == 200 {
			if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
				t.Fatal(err)
			}
		}
		return result
	}
	preview := request(contents, false, "", 200)
	if preview["valid"] != true || preview["committed"] != false {
		t.Fatal("valid file did not preview")
	}
	var count int64
	tx.Model(&models.Player{}).Where("name=?", "Synthetic Imported Player").Count(&count)
	if count != 0 {
		t.Fatal("preview created a player")
	}
	request(contents, true, "stale-hash", 409)
	result := request(contents, true, preview["preview_hash"].(string), 200)
	if len(result["created_player_ids"].([]any)) != 1 {
		t.Fatal("confirmed import did not create exactly one identity")
	}
	var imported models.Player
	if err := tx.Where("name=?", "Synthetic Imported Player").First(&imported).Error; err != nil || imported.PersonID == nil || imported.UUID == "" {
		t.Fatal("import lacks permanent identity")
	}
	duplicate := request(contents, false, "", 200)
	if duplicate["valid"] != false {
		t.Fatal("duplicate identity/reference/shirt was accepted")
	}
	request(contents, true, preview["preview_hash"].(string), 409)
	tx.Model(&models.Player{}).Where("name=?", "Synthetic Imported Player").Count(&count)
	if count != 1 {
		t.Fatal("duplicate confirmation changed existing records")
	}
	actor = models.User{ID: 99999, Role: models.Scout}
	request(contents, false, "", 403)
}
