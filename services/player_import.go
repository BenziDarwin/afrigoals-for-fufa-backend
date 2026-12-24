package services

import (
	"afrigoals.com/database"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"io"
	"strconv"
	"strings"
	"time"
)

type playerImportRow struct {
	Row                 int      `json:"row"`
	Name                string   `json:"name"`
	CountryCode         string   `json:"country_code"`
	DateOfBirth         string   `json:"date_of_birth"`
	Position            string   `json:"position"`
	JerseyNumber        int      `json:"jersey_number"`
	FederationReference string   `json:"federation_reference"`
	Source              string   `json:"source"`
	Errors              []string `json:"errors"`
	nationality         string
	birthDate           time.Time
}

func validatePlayerImport(tx *gorm.DB, club uint, records [][]string) ([]playerImportRow, error) {
	if len(records) < 2 {
		return nil, fiber.NewError(400, "Include a header and at least one player")
	}
	allowed := map[string]bool{"name": true, "country_code": true, "date_of_birth": true, "position": true, "jersey_number": true, "federation_reference": true, "source": true}
	columns := map[string]int{}
	for index, header := range records[0] {
		header = strings.TrimSpace(header)
		if !allowed[header] {
			return nil, fiber.NewError(400, "Unknown column: "+header)
		}
		if _, exists := columns[header]; exists {
			return nil, fiber.NewError(400, "Duplicate header: "+header)
		}
		columns[header] = index
	}
	for _, required := range []string{"name", "country_code", "date_of_birth", "position", "source"} {
		if _, exists := columns[required]; !exists {
			return nil, fiber.NewError(400, "Missing required column: "+required)
		}
	}
	countries := []models.Country{}
	if err := tx.Find(&countries).Error; err != nil {
		return nil, err
	}
	countryNames := map[string]string{}
	for _, country := range countries {
		countryNames[country.Code] = country.Name
	}
	identities := map[string]bool{}
	jerseys := map[int]bool{}
	references := map[string]bool{}
	rows := []playerImportRow{}
	for index, record := range records[1:] {
		empty := true
		for _, value := range record {
			if strings.TrimSpace(value) != "" {
				empty = false
				break
			}
		}
		if empty {
			continue
		}
		get := func(name string) string {
			column, exists := columns[name]
			if !exists || column >= len(record) {
				return ""
			}
			return strings.TrimSpace(record[column])
		}
		row := playerImportRow{Row: index + 2, Name: get("name"), CountryCode: strings.ToUpper(get("country_code")), DateOfBirth: get("date_of_birth"), Position: get("position"), FederationReference: get("federation_reference"), Source: get("source"), Errors: []string{}}
		if len(record) > len(records[0]) {
			row.Errors = append(row.Errors, "More values than headers")
		}
		for _, value := range record {
			if len(value) > 240 {
				row.Errors = append(row.Errors, "A field exceeds 240 characters")
				break
			}
		}
		if !academyName(row.Name) {
			row.Errors = append(row.Errors, "Name is required and must not exceed 160 characters")
		}
		row.nationality = countryNames[row.CountryCode]
		if row.nationality == "" {
			row.Errors = append(row.Errors, "Country must be a directory ISO code")
		}
		birthday, e := time.Parse("2006-01-02", row.DateOfBirth)
		if e != nil || birthday.After(time.Now()) || birthday.Before(time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)) {
			row.Errors = append(row.Errors, "Birth date must be a valid YYYY-MM-DD date")
		}
		row.birthDate = birthday
		if !academyName(row.Position) {
			row.Errors = append(row.Errors, "Position is required")
		}
		if row.Source == "" {
			row.Errors = append(row.Errors, "A registration source is required")
		}
		if jersey := get("jersey_number"); jersey != "" {
			number, e := strconv.Atoi(jersey)
			if e != nil || number < 0 || number > 99 {
				row.Errors = append(row.Errors, "Shirt number must be 0–99")
			}
			row.JerseyNumber = number
		}
		key := strings.ToLower(row.Name) + "|" + row.DateOfBirth
		if identities[key] {
			row.Errors = append(row.Errors, "Repeated identity in this file; review before importing")
		}
		identities[key] = true
		if row.JerseyNumber > 0 {
			if jerseys[row.JerseyNumber] {
				row.Errors = append(row.Errors, "Repeated shirt number in this file")
			}
			jerseys[row.JerseyNumber] = true
		}
		if row.FederationReference != "" {
			reference := row.CountryCode + "|" + strings.ToLower(row.FederationReference)
			if references[reference] {
				row.Errors = append(row.Errors, "Repeated federation reference in this file")
			}
			references[reference] = true
		}
		var duplicate int64
		if !birthday.IsZero() {
			if err := tx.Model(&models.Player{}).Where("LOWER(name)=? AND date_of_birth::date=?::date", strings.ToLower(row.Name), birthday).Count(&duplicate).Error; err != nil {
				return nil, err
			}
			if duplicate > 0 {
				row.Errors = append(row.Errors, "An existing identity may match; ask an administrator to review")
			}
		}
		if row.JerseyNumber > 0 {
			if err := tx.Model(&models.Player{}).Where("club_id=? AND jersey_number=?", club, row.JerseyNumber).Count(&duplicate).Error; err != nil {
				return nil, err
			}
			if duplicate > 0 {
				row.Errors = append(row.Errors, "Shirt number is already assigned at this team")
			}
		}
		if row.FederationReference != "" {
			if err := tx.Model(&models.PlayerPassport{}).Where("LOWER(federation_reference)=?", strings.ToLower(row.FederationReference)).Count(&duplicate).Error; err != nil {
				return nil, err
			}
			if duplicate > 0 {
				row.Errors = append(row.Errors, "Federation reference needs administrator review")
			}
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, fiber.NewError(400, "No player records were found")
	}
	return rows, nil
}

func ImportTeamPlayers(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	clubID, err := academyID(c, "club_id")
	if err != nil {
		return err
	}
	if !middleware.CanManageClub(actor, clubID) {
		return fiber.ErrForbidden
	}
	var club models.Club
	if err := database.DB.First(&club, clubID).Error; err != nil {
		return academyWriteError(err)
	}
	if nationalTeam(club) {
		return fiber.NewError(400, "Import players into their club squad; national call-ups retain those profiles")
	}
	header, err := c.FormFile("file")
	if err != nil || header.Size > importMaxBytes {
		return fiber.NewError(400, "Provide a CSV or XLSX file no larger than 2 MB")
	}
	file, err := header.Open()
	if err != nil {
		return fiber.ErrBadRequest
	}
	defer file.Close()
	body, err := io.ReadAll(io.LimitReader(file, importMaxBytes+1))
	if err != nil {
		return fiber.ErrBadRequest
	}
	records, err := readPlayerImport(header.Filename, body)
	if err != nil {
		return fiber.NewError(400, err.Error())
	}
	digest := sha256.Sum256(append([]byte(fmt.Sprintf("%d:", clubID)), body...))
	fingerprint := hex.EncodeToString(digest[:])
	commit := c.FormValue("commit") == "true"
	if commit && c.FormValue("preview_hash") != fingerprint {
		return fiber.NewError(409, "Preview this unchanged file for the selected team before importing")
	}
	var rows []playerImportRow
	created := []uint{}
	valid := true
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if commit {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(1729, 1)").Error; err != nil {
				return err
			}
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&club, clubID).Error; err != nil {
				return err
			}
		}
		var err error
		rows, err = validatePlayerImport(tx, clubID, records)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if len(row.Errors) > 0 {
				valid = false
			}
		}
		if !commit {
			return nil
		}
		if !valid {
			return fiber.NewError(409, "Resolve all preview errors before importing; no players were added")
		}
		for _, row := range rows {
			player := models.Player{Name: row.Name, ClubID: clubID, DateOfBirth: row.birthDate, CountryCode: &row.CountryCode, Nationality: row.nationality, Position: row.Position, JerseyNumber: row.JerseyNumber}
			if err := tx.Create(&player).Error; err != nil {
				return err
			}
			profile := models.PlayerPassport{PlayerID: player.ID, RegisteredName: row.Name, FederationReference: row.FederationReference, VerificationStatus: "unverified", UpdatedBy: actor.ID}
			if err := tx.Create(&profile).Error; err != nil {
				return err
			}
			if err := tx.Create(&models.AccessAudit{ActorID: &actor.ID, Action: "player_imported", ResourceType: "player", ResourceID: player.ID, Purpose: row.Source, Outcome: "allowed"}).Error; err != nil {
				return err
			}
			created = append(created, player.ID)
		}
		return nil
	})
	if err != nil {
		return academyWriteError(err)
	}
	c.Set("Cache-Control", "private, no-store")
	c.Locals("authorised_player_import_preview", true)
	return c.JSON(fiber.Map{"preview_hash": fingerprint, "valid": valid, "rows": rows, "created_player_ids": created, "committed": commit})
}
