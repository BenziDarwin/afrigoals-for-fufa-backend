package services

import (
	"afrigoals.com/models"
	"testing"
)

func TestDashboardScope(t *testing.T) {
	cases := []struct{ name, discipline, category, want string }{
		{"academy", "football", "academy", "academy"},
		{"futsal", "futsal", "club", "futsal"},
		{"academy futsal", "futsal", "academy", "futsal"},
		{"senior", "football", "club", "football"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id := uint(11)
			got := dashboardScope(models.User{LeagueID: &id, League: &models.League{Name: "Assigned competition", Discipline: tc.discipline, CompetitionType: tc.category}})
			if got["workspace_type"] != tc.want || got["competition_name"] != "Assigned competition" || got["league_id"] != &id {
				t.Fatalf("unexpected scope: %v", got)
			}
		})
	}
	if dashboardScope(models.User{})["workspace_type"] != "football" {
		t.Fatal("unassigned users must retain default context")
	}
}
