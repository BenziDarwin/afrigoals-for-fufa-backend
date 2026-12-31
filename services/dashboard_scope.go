package services

import "afrigoals.com/models"

// The signed-in account's approved assignment determines context, never a URL preference.
func dashboardScope(user models.User) map[string]any {
	discipline, name, team := "football", "", ""
	if user.League != nil {
		discipline = user.League.Discipline
		name = user.League.Name
	}
	if user.Club != nil {
		discipline = user.Club.Discipline
		team = user.Club.Name
	}
	if discipline == "" {
		discipline = "football"
	}
	kind, workspace := "club", "football"
	if user.League != nil {
		kind = user.League.CompetitionType
	}
	if discipline == "futsal" {
		workspace = "futsal"
	} else if kind == "academy" {
		workspace = "academy"
	}
	return map[string]any{"workspace_type": workspace, "competition_type": kind, "discipline": discipline, "competition_name": name, "team_name": team, "league_id": user.LeagueID, "club_id": user.ClubID}
}
