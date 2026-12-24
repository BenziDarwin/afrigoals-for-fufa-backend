package testdb

import (
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Academy creates a transaction-local synthetic schema and rehearses the new
// migration pairs. No existing identities or production credentials are used.
func Academy(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("AFRIGOALS_ACADEMY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AFRIGOALS_ACADEMY_TEST_DATABASE_URL is required")
	}
	parsed, err := url.Parse(dsn)
	if err != nil || parsed.Hostname() != "127.0.0.1" || parsed.Path != "/academy_pilot_test" {
		t.Fatal("Migration rehearsals require the dedicated local academy_pilot_test fixture database")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	t.Cleanup(func() { _ = tx.Rollback().Error })
	schema := "academy_fixture_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if err := tx.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("SET LOCAL search_path=" + schema + ",public").Error; err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join("..", "migrations", "*.up.sql"))
	if err != nil || len(files) == 0 {
		t.Fatal("Cannot find repository migrations", err)
	}
	sort.Strings(files)
	apply := func(file string) {
		t.Helper()
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		statement := strings.ReplaceAll(string(body), "public.", schema+".")
		if err := tx.Exec(statement).Error; err != nil {
			t.Fatalf("Migration %s failed: %v", filepath.Base(file), err)
		}
	}
	var additions []string
	for _, file := range files {
		if filepath.Base(file) >= "000024_" {
			additions = append(additions, file)
			continue
		}
		apply(file)
	}
	// Fixed synthetic fixtures establish identity/history before the extension.
	legacySQL := `
INSERT INTO users(uuid,email,password,role,full_name) VALUES(gen_random_uuid(),'legacy-synthetic@example.invalid','unused','afrigoals_admin','Synthetic legacy administrator');
INSERT INTO leagues(uuid,name,country) VALUES(gen_random_uuid(),'Synthetic legacy league','Uganda');
INSERT INTO clubs(uuid,name,country,team_type) VALUES(gen_random_uuid(),'Synthetic legacy home','Uganda','club'),(gen_random_uuid(),'Synthetic legacy away','Uganda','club');
INSERT INTO players(uuid,club_id,name,jersey_number,position,date_of_birth,nationality) VALUES(gen_random_uuid(),1,'Synthetic legacy player',7,'Midfielder','2008-01-01','Uganda');
INSERT INTO matches(uuid,home_club_id,away_club_id,league_id,date) VALUES(gen_random_uuid(),1,2,1,'2026-12-01');
INSERT INTO formations(uuid,match_id,club_id,formation) VALUES(gen_random_uuid(),1,1,'4-4-2');
INSERT INTO lineup_players(uuid,formation_id,player_id,name,jersey_number,position,x,y) VALUES(gen_random_uuid(),1,1,'Synthetic legacy player',7,'Midfielder',0.5,0.5);`
	if err := tx.Exec(legacySQL).Error; err != nil {
		t.Fatal(err)
	}
	var before string
	identitySQL := "SELECT uuid::text||':'||club_id::text FROM players WHERE id=1"
	if err := tx.Raw(identitySQL).Scan(&before).Error; err != nil {
		t.Fatal(err)
	}
	for _, file := range additions {
		apply(file)
	}
	for index := len(additions) - 1; index >= 0; index-- {
		apply(strings.TrimSuffix(additions[index], ".up.sql") + ".down.sql")
	}
	for _, file := range additions {
		apply(file)
	}
	var after string
	if err := tx.Raw(identitySQL).Scan(&after).Error; err != nil || before != after {
		t.Fatal("Migration rehearsal changed the permanent player identity/club", err)
	}
	var historicalShirt int
	if err := tx.Raw("SELECT jersey_number FROM lineup_players WHERE player_id=1").Scan(&historicalShirt).Error; err != nil || historicalShirt != 7 {
		t.Fatal("Migration rehearsal changed historical lineup data", err)
	}
	if len(additions) == 0 {
		t.Fatal("No academy migrations found")
	}
	return tx
}
