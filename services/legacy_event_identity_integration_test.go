package services

import (
	"afrigoals.com/internal/testdb"
	"os"
	"strings"
	"testing"
)

func TestLegacyEventIdentityRepairIntegration(t *testing.T) {
	tx := testdb.Academy(t)
	if err := tx.Exec("CREATE TEMP TABLE legacy_events_fixture(id bigint NOT NULL); INSERT INTO legacy_events_fixture VALUES (7),(18),(91)").Error; err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile("../migrations/000029_structured_analysis_events.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	repair := strings.Split(string(body), "-- Extend the canonical analyst events")[0]
	repair = strings.ReplaceAll(repair, "public.analysis_events", "pg_temp.legacy_events_fixture")
	for i := 0; i < 2; i++ {
		if err := tx.Exec(repair).Error; err != nil {
			t.Fatal(err)
		}
	}
	var count int64
	if err := tx.Table("pg_temp.legacy_events_fixture").Count(&count).Error; err != nil || count != 3 {
		t.Fatalf("legacy events changed: count=%d err=%v", count, err)
	}
	if err := tx.SavePoint("before_duplicate").Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("INSERT INTO pg_temp.legacy_events_fixture VALUES(18)").Error; err == nil {
		t.Fatal("identity repair did not enforce uniqueness")
	}
	if err := tx.RollbackTo("before_duplicate").Error; err != nil {
		t.Fatal(err)
	}
}
