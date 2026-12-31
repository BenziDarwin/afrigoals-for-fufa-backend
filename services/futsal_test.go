package services

import (
	"afrigoals.com/models"
	"testing"
)

func TestFutsalRollingSubstitutions(t *testing.T) {
	club := uint(10)
	id := func(v uint) *uint { return &v }
	roster := []substitutionPlayer{{PlayerID: 1, ClubID: club, Starter: true}, {PlayerID: 2, ClubID: club}}
	swap := func(off, on uint, time float64) models.AnalysisEvent {
		return models.AnalysisEvent{Type: "substitution", TeamID: &club, PlayerID: id(off), SecondaryPlayerID: id(on), TimestampSeconds: time}
	}
	events := []models.AnalysisEvent{swap(1, 2, 10), swap(2, 1, 20), swap(1, 2, 30)}
	if err := validateSubstitutionTimeline(roster, events, true); err != nil {
		t.Fatalf("legal rolling re-entry rejected: %v", err)
	}
	if validateSubstitutionTimeline(roster, events) == nil {
		t.Fatal("football allowed rolling re-entry")
	}
	events = append(events, models.AnalysisEvent{Type: "red_card", PlayerID: id(1), TimestampSeconds: 40}, swap(2, 1, 50))
	if validateSubstitutionTimeline(roster, events, true) == nil {
		t.Fatal("dismissed player returned")
	}
}

func TestFutsalGeometryUsesCourtDimensions(t *testing.T) {
	x, y, endX, endY := 10.0, 50.0, 20.0, 50.0
	event := models.AnalysisEvent{Type: "pass", StartX: &x, StartY: &y, EndX: &endX, EndY: &endY, AttackingDirection: "LEFT_TO_RIGHT"}
	match := models.Match{Discipline: "futsal", GameSettings: models.DefaultGameSettings("futsal")}
	geometry, err := eventGeometry(event, matchDefinitions(match))
	if err != nil {
		t.Fatal(err)
	}
	if geometry.DistanceM == nil || *geometry.DistanceM != 4 {
		t.Fatalf("court pass should be 4m: %+v", geometry)
	}
	endX = 90
	x = 70
	geometry, err = eventGeometry(event, matchDefinitions(match))
	if err != nil || geometry.BoxEntry == nil || !*geometry.BoxEntry {
		t.Fatalf("futsal penalty area entry not derived: %+v %v", geometry, err)
	}
}
