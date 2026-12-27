package services

import (
	"afrigoals.com/models"
	"testing"
)

func TestSubstitutionTimeline(t *testing.T) {
	roster := []substitutionPlayer{{PlayerID: 1, ClubID: 10, Starter: true}, {PlayerID: 2, ClubID: 10, Starter: true}, {PlayerID: 3, ClubID: 10}, {PlayerID: 4, ClubID: 10}, {PlayerID: 5, ClubID: 20}}
	club := uint(10)
	video := uint(1)
	id := func(n uint) *uint { return &n }
	makeEvent := func(off, on uint, time float64) models.AnalysisEvent {
		return models.AnalysisEvent{ID: uint(time), Type: "substitution", TeamID: &club, VideoID: &video, PlayerID: id(off), SecondaryPlayerID: id(on), TimestampSeconds: time}
	}
	tests := []struct {
		name   string
		events []models.AnalysisEvent
		valid  bool
	}{{"valid change", []models.AnalysisEvent{makeEvent(1, 3, 30)}, true}, {"incoming later leaves", []models.AnalysisEvent{makeEvent(1, 3, 30), makeEvent(3, 4, 60)}, true}, {"outgoing already left", []models.AnalysisEvent{makeEvent(1, 3, 30), makeEvent(1, 4, 60)}, false}, {"same player", []models.AnalysisEvent{makeEvent(1, 1, 30)}, false}, {"opposing team", []models.AnalysisEvent{makeEvent(1, 5, 30)}, false}, {"incoming starter", []models.AnalysisEvent{makeEvent(1, 2, 30)}, false}, {"duplicate incoming", []models.AnalysisEvent{makeEvent(1, 3, 30), makeEvent(2, 3, 60)}, false}, {"invalid historical insertion", []models.AnalysisEvent{makeEvent(1, 3, 30), makeEvent(3, 4, 20)}, false}, {"dismissed outgoing", []models.AnalysisEvent{{ID: 1, Type: "red_card", VideoID: &video, PlayerID: id(1), TimestampSeconds: 20}, makeEvent(1, 3, 30)}, false}}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateSubstitutionTimeline(roster, test.events)
			if (err == nil) != test.valid {
				t.Fatalf("valid=%v error=%v", test.valid, err)
			}
		})
	}
}
