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
	return map[string]any{"discipline": discipline, "competition_name": name, "team_name": team, "league_id": user.LeagueID, "club_id": user.ClubID}
}
