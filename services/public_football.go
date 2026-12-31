package services

import (
	"afrigoals.com/database"
	"afrigoals.com/models"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Public projections expose fixture metadata and aggregate analyst counts only, never private reports or player identities.
type publicFixture struct {
	Discipline        string          `json:"discipline"`
	GameSettings      json.RawMessage `json:"game_settings"`
	SeasonID          *uint           `json:"season_id"`
	SeasonName        string          `json:"season_name"`
	CompetitionFormat string          `json:"competition_format"`
	Stage             string          `json:"stage"`
	GroupName         string          `json:"group_name"`
	RoundName         string          `json:"round_name"`

	KickoffConfirmed bool      `json:"kickoff_confirmed"`
	ID               uint      `json:"id"`
	CompetitionID    *uint     `json:"competition_id"`
	Competition      string    `json:"competition"`
	Category         string    `json:"category"`
	Country          string    `json:"country"`
	HomeID           uint      `json:"home_id"`
	HomeName         string    `json:"home_name"`
	AwayID           uint      `json:"away_id"`
	AwayName         string    `json:"away_name"`
	Date             time.Time `json:"date"`
	HomeScore        *int      `json:"home_score"`
	AwayScore        *int      `json:"away_score"`
	Headline         string    `json:"headline"`
	Summary          string    `json:"summary"`
	EventCount       int       `json:"event_count"`
}

func publicFixturesQuery(db *gorm.DB) *gorm.DB {
	return db.Table("matches m").Select(`m.id,m.discipline,m.game_settings,cs.id AS season_id,COALESCE(cs.name,'') AS season_name,COALESCE(cs.competition_format,l.competition_format,'league') AS competition_format,COALESCE(fs.stage,'') AS stage,COALESCE(fs.group_name,'') AS group_name,COALESCE(fs.round_name,'') AS round_name,m.kickoff_confirmed,m.league_id AS competition_id,COALESCE(l.name,'Competition') AS competition,CASE WHEN h.team_type='national' AND a.team_type='national' THEN 'international' ELSE COALESCE(l.competition_type,'club') END AS category,COALESCE(l.country,'') AS country,m.home_club_id AS home_id,h.name AS home_name,m.away_club_id AS away_id,a.name AS away_name,m.date,m.score_home AS home_score,m.score_away AS away_score,COALESCE(p.headline,'') AS headline,COALESCE(p.summary,'') AS summary,(SELECT count(*) FROM analysis_events e WHERE e.match_id=m.id) AS event_count`).Joins("JOIN clubs h ON h.id=m.home_club_id AND h.deleted_at IS NULL").Joins("JOIN clubs a ON a.id=m.away_club_id AND a.deleted_at IS NULL").Joins("LEFT JOIN leagues l ON l.id=m.league_id AND l.deleted_at IS NULL").Joins("LEFT JOIN competition_fixture_slots fs ON fs.match_id=m.id").Joins("LEFT JOIN competition_seasons cs ON cs.id=fs.season_id AND cs.league_id=m.league_id").Joins("LEFT JOIN match_publications p ON p.match_id=m.id AND p.withdrawn_at IS NULL AND p.published_at <= ?", time.Now().UTC()).Where("m.deleted_at IS NULL")
}
func PublicFixtures(c *fiber.Ctx) error {
	rows := []publicFixture{}
	if err := publicFixturesQuery(database.DB).Order("m.date DESC,m.id DESC").Limit(200).Scan(&rows).Error; err != nil {
		return academyWriteError(err)
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(fiber.Map{"matches": rows})
}
func PublicFixture(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil || id == 0 {
		return fiber.ErrNotFound
	}
	var row publicFixture
	result := publicFixturesQuery(database.DB).Where("m.id=?", id).Scan(&row)
	if result.Error != nil {
		return academyWriteError(result.Error)
	}
	if result.RowsAffected == 0 {
		return fiber.ErrNotFound
	}
	c.Set("Cache-Control", "no-store")
	var events []models.AnalysisEvent
	if err := database.DB.Select("type,team_id,notes,pitch_zone,outcome").Where("match_id=?", id).Find(&events).Error; err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"match": row, "statistics": aggregatePublicEvents(row, events)})
}

type publicLineupPlayer struct {
	Captain         bool    `json:"captain"`
	PenaltiesSaved  int     `json:"penalties_saved"`
	PenaltiesMissed int     `json:"penalties_missed"`
	Injuries        int     `json:"injuries"`
	Assists         int     `json:"assists"`
	OwnGoals        int     `json:"own_goals"`
	PlayerID        uint    `json:"player_id"`
	X               float64 `json:"x"`
	Y               float64 `json:"y"`
	Goals           int     `json:"goals"`
	YellowCards     int     `json:"yellow_cards"`
	RedCards        int     `json:"red_cards"`
	Name            string  `json:"name"`
	JerseyNumber    int     `json:"jersey_number"`
	Position        string  `json:"position"`
}

type publicMatchLineup struct {
	ClubID      uint                 `json:"club_id"`
	ClubName    string               `json:"club_name"`
	Formation   string               `json:"formation"`
	Starting    []publicLineupPlayer `json:"starting"`
	Substitutes []publicLineupPlayer `json:"substitutes"`
}

type publicStandingTeam struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type publicStandingResult struct {
	HomeID    uint `gorm:"column:home_id"`
	AwayID    uint `gorm:"column:away_id"`
	HomeScore int  `gorm:"column:home_score"`
	AwayScore int  `gorm:"column:away_score"`
}

type publicStanding struct {
	Position       int    `json:"position"`
	ClubID         uint   `json:"club_id"`
	ClubName       string `json:"club_name"`
	Played         int    `json:"played"`
	Won            int    `json:"won"`
	Drawn          int    `json:"drawn"`
	Lost           int    `json:"lost"`
	GoalsFor       int    `json:"goals_for"`
	GoalsAgainst   int    `json:"goals_against"`
	GoalDifference int    `json:"goal_difference"`
	Points         int    `json:"points"`
}

type publicMeeting struct {
	ID          uint      `json:"id"`
	Date        time.Time `json:"date"`
	Competition string    `json:"competition"`
	HomeName    string    `json:"home_name"`
	AwayName    string    `json:"away_name"`
	HomeScore   *int      `json:"home_score"`
	AwayScore   *int      `json:"away_score"`
}

func calculatePublicStandings(teams []publicStandingTeam, results []publicStandingResult) []publicStanding {
	return calculatePublicStandingsWithRules(teams, results, 3, 1, 0, 0, 0)
}
func calculatePublicStandingsWithRules(teams []publicStandingTeam, results []publicStandingResult, win, draw, loss, bonusMargin, bonusPoints int) []publicStanding {
	rows := make(map[uint]*publicStanding, len(teams))
	for _, team := range teams {
		rows[team.ID] = &publicStanding{ClubID: team.ID, ClubName: team.Name}
	}
	for _, result := range results {
		home, homeExists := rows[result.HomeID]
		away, awayExists := rows[result.AwayID]
		if !homeExists || !awayExists {
			continue
		}
		home.Played++
		away.Played++
		home.GoalsFor += result.HomeScore
		home.GoalsAgainst += result.AwayScore
		away.GoalsFor += result.AwayScore
		away.GoalsAgainst += result.HomeScore
		switch {
		case result.HomeScore > result.AwayScore:
			home.Won++
			home.Points += win
			if bonusMargin > 0 && result.HomeScore-result.AwayScore >= bonusMargin {
				home.Points += bonusPoints
			}
			away.Points += loss
			away.Lost++
		case result.HomeScore < result.AwayScore:
			away.Won++
			away.Points += win
			if bonusMargin > 0 && result.AwayScore-result.HomeScore >= bonusMargin {
				away.Points += bonusPoints
			}
			home.Points += loss
			home.Lost++
		default:
			home.Drawn++
			away.Drawn++
			home.Points += draw
			away.Points += draw
		}
	}
	standings := make([]publicStanding, 0, len(rows))
	for _, row := range rows {
		row.GoalDifference = row.GoalsFor - row.GoalsAgainst
		standings = append(standings, *row)
	}
	sort.Slice(standings, func(i, j int) bool {
		a, b := standings[i], standings[j]
		if a.Points != b.Points {
			return a.Points > b.Points
		}
		if a.GoalDifference != b.GoalDifference {
			return a.GoalDifference > b.GoalDifference
		}
		if a.GoalsFor != b.GoalsFor {
			return a.GoalsFor > b.GoalsFor
		}
		if a.Won != b.Won {
			return a.Won > b.Won
		}
		return strings.ToLower(a.ClubName) < strings.ToLower(b.ClubName)
	})
	for i := range standings {
		standings[i].Position = i + 1
	}
	return standings
}

func PublicMatchInsights(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil || id == 0 {
		return fiber.ErrNotFound
	}
	var match publicFixture
	result := publicFixturesQuery(database.DB).Where("m.id=?", id).Scan(&match)
	if result.Error != nil {
		return academyWriteError(result.Error)
	}
	if result.RowsAffected == 0 {
		return fiber.ErrNotFound
	}

	clubNames := map[uint]string{match.HomeID: match.HomeName, match.AwayID: match.AwayName}
	formations := []models.Formation{}
	if err := database.DB.Preload("Lineup").Preload("Substitutes").
		Where("match_id = ?", id).Order("id ASC").Find(&formations).Error; err != nil {
		return academyWriteError(err)
	}
	lineups := make([]publicMatchLineup, 0, len(formations))
	for _, formation := range formations {
		clubName, isMatchClub := clubNames[formation.ClubID]
		if !isMatchClub {
			continue
		}
		lineup := publicMatchLineup{
			ClubID:      formation.ClubID,
			ClubName:    clubName,
			Formation:   formation.Formation,
			Starting:    make([]publicLineupPlayer, 0, len(formation.Lineup)),
			Substitutes: make([]publicLineupPlayer, 0, len(formation.Substitutes)),
		}
		for _, player := range formation.Lineup {
			lineup.Starting = append(lineup.Starting, publicLineupPlayer{
				Captain: formation.CaptainPlayerID != nil && *formation.CaptainPlayerID == player.PlayerID, PlayerID: player.PlayerID, X: player.X, Y: player.Y, Name: player.Name, JerseyNumber: player.JerseyNumber, Position: player.Position,
			})
		}
		for _, player := range formation.Substitutes {
			lineup.Substitutes = append(lineup.Substitutes, publicLineupPlayer{
				PlayerID: player.PlayerID, Name: player.Name, JerseyNumber: player.JerseyNumber, Position: player.Position,
			})
		}
		lineups = append(lineups, lineup)
	}

	roster, err := substitutionRoster(database.DB, models.Match{Model: gorm.Model{ID: uint(id)}, HomeClubID: match.HomeID, AwayClubID: match.AwayID})
	if err != nil {
		return academyWriteError(err)
	}
	matchEvents := []models.AnalysisEvent{}
	if err := database.DB.Select("id,type,outcome,team_id,player_id,secondary_player_id,timestamp_seconds,match_clock_seconds,period,video_id").Where("match_id=? AND type IN ?", id, []string{"substitution", "goal", "assist", "own_goal", "yellow_card", "red_card", "penalty_saved", "penalty_missed", "penalty", "injury"}).Order("timestamp_seconds,id").Find(&matchEvents).Error; err != nil {
		return academyWriteError(err)
	}
	for i := range lineups {
		applyBadges := func(players []publicLineupPlayer) {
			for j := range players {
				assists := map[string]bool{}
				for _, e := range matchEvents {
					if e.Type == "penalty_saved" && e.SecondaryPlayerID != nil && *e.SecondaryPlayerID == players[j].PlayerID {
						players[j].PenaltiesMissed++
					}
					if e.Type == "penalty" && e.Outcome != nil && *e.Outcome == "saved" && e.SecondaryPlayerID != nil && *e.SecondaryPlayerID == players[j].PlayerID {
						players[j].PenaltiesSaved++
					}

					if e.TeamID == nil || *e.TeamID == lineups[i].ClubID {
						if (e.Type == "goal" && e.SecondaryPlayerID != nil && *e.SecondaryPlayerID == players[j].PlayerID) || (e.Type == "assist" && e.PlayerID != nil && *e.PlayerID == players[j].PlayerID) {
							video := uint(0)
							if e.VideoID != nil {
								video = *e.VideoID
							}
							assists[fmt.Sprintf("%d:%.3f", video, e.TimestampSeconds)] = true
						}
					}
					if e.PlayerID == nil || *e.PlayerID != players[j].PlayerID || e.TeamID != nil && *e.TeamID != lineups[i].ClubID {
						continue
					}
					switch e.Type {
					case "penalty_saved":
						players[j].PenaltiesSaved++
					case "penalty_missed":
						players[j].PenaltiesMissed++
					case "penalty":
						if e.Outcome != nil && (*e.Outcome == "saved" || *e.Outcome == "missed") {
							players[j].PenaltiesMissed++
						}
					case "injury":
						players[j].Injuries++
					case "goal":
						players[j].Goals++
					case "assist": // Counted with linked goal assists above.
					case "own_goal":
						players[j].OwnGoals++
					case "yellow_card":
						players[j].YellowCards++
					case "red_card":
						players[j].RedCards++
					}
				}
				players[j].Assists = len(assists)
			}
		}
		applyBadges(lineups[i].Starting)
		applyBadges(lineups[i].Substitutes)
	}
	substitutions := substitutionViews(roster, matchEvents)
	standings := []publicStanding{}
	var competitionFormat string
	if match.CompetitionID != nil {
		if err := database.DB.Model(&models.League{}).Select("competition_format").Where("id=?", *match.CompetitionID).Scan(&competitionFormat).Error; err != nil {
			return academyWriteError(err)
		}
	}
	if match.CompetitionID != nil && competitionFormat == "league" {
		teams := []publicStandingTeam{}
		if err := database.DB.Table("clubs").
			Select("id, name").
			Where("deleted_at IS NULL AND (id IN (SELECT club_id FROM club_leagues WHERE league_id = ?) OR id IN (SELECT home_club_id FROM matches WHERE league_id = ? AND deleted_at IS NULL) OR id IN (SELECT away_club_id FROM matches WHERE league_id = ? AND deleted_at IS NULL))",
				*match.CompetitionID, *match.CompetitionID, *match.CompetitionID).
			Order("name, id").Scan(&teams).Error; err != nil {
			return academyWriteError(err)
		}
		results := []publicStandingResult{}
		if err := database.DB.Table("matches").
			Select("home_club_id AS home_id, away_club_id AS away_id, score_home AS home_score, score_away AS away_score").
			Where("league_id = ? AND deleted_at IS NULL AND score_home IS NOT NULL AND score_away IS NOT NULL AND id NOT IN (SELECT match_id FROM competition_fixture_slots WHERE stage='knockout')", *match.CompetitionID).
			Find(&results).Error; err != nil {
			return academyWriteError(err)
		}
		standings = calculatePublicStandings(teams, results)
	}

	meetings := []publicFixture{}
	if err := publicFixturesQuery(database.DB).
		Where("((m.home_club_id = ? AND m.away_club_id = ?) OR (m.home_club_id = ? AND m.away_club_id = ?)) AND m.id <> ? AND m.date < ? AND m.score_home IS NOT NULL AND m.score_away IS NOT NULL",
			match.HomeID, match.AwayID, match.AwayID, match.HomeID, id, match.Date).
		Order("m.date DESC, m.id DESC").Limit(10).Scan(&meetings).Error; err != nil {
		return academyWriteError(err)
	}
	headToHead := make([]publicMeeting, 0, len(meetings))
	for _, meeting := range meetings {
		headToHead = append(headToHead, publicMeeting{
			ID: meeting.ID, Date: meeting.Date, Competition: meeting.Competition,
			HomeName: meeting.HomeName, AwayName: meeting.AwayName,
			HomeScore: meeting.HomeScore, AwayScore: meeting.AwayScore,
		})
	}

	c.Set("Cache-Control", "no-store")
	return c.JSON(fiber.Map{
		"lineups":       lineups,
		"substitutions": substitutions,
		"table":         standings,
		"head_to_head":  headToHead,
	})
}

type publicArticle struct {
	ID            uint       `json:"id"`
	Title         string     `json:"title"`
	Slug          string     `json:"slug"`
	Excerpt       string     `json:"excerpt"`
	Content       string     `json:"content,omitempty"`
	FeaturedImage string     `json:"featured_image"`
	Category      string     `json:"category"`
	AuthorName    string     `json:"author_name"`
	PublishedAt   *time.Time `json:"published_at"`
}

func publicArticlesQuery(db *gorm.DB, detail bool) *gorm.DB {
	fields := "id,title,slug,excerpt,featured_image,category,author_name,published_at"
	if detail {
		fields += ",content"
	}
	return db.Table("articles").Select(fields).Where("deleted_at IS NULL AND published=true AND published_at IS NOT NULL AND published_at <= ?", time.Now().UTC())
}
func PublicArticles(c *fiber.Ctx) error {
	rows := []publicArticle{}
	if err := publicArticlesQuery(database.DB, false).Order("published_at DESC,id DESC").Limit(50).Scan(&rows).Error; err != nil {
		return academyWriteError(err)
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(fiber.Map{"articles": rows})
}
func PublicArticle(c *fiber.Ctx) error {
	var row publicArticle
	result := publicArticlesQuery(database.DB, true).Where("slug=?", c.Params("slug")).Scan(&row)
	if result.Error != nil {
		return academyWriteError(result.Error)
	}
	if result.RowsAffected == 0 {
		return fiber.ErrNotFound
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(fiber.Map{"article": row})
}

type publicTeamStats struct {
	TeamID          uint           `json:"team_id"`
	Name            string         `json:"name"`
	EventCount      int            `json:"event_count"`
	Types           map[string]int `json:"types"`
	Zones           map[string]int `json:"zones"`
	CompletedPasses int            `json:"completed_passes"`
	FailedPasses    int            `json:"failed_passes"`
	UnknownPasses   int            `json:"unknown_passes"`
}
type publicMatchStats struct {
	Total      int             `json:"total_events"`
	ZoneTagged int             `json:"zone_tagged_events"`
	Unassigned int             `json:"unassigned_events"`
	Home       publicTeamStats `json:"home"`
	Away       publicTeamStats `json:"away"`
}

func aggregatePublicEvents(match publicFixture, events []models.AnalysisEvent) publicMatchStats {
	makeTeam := func(id uint, name string) publicTeamStats {
		return publicTeamStats{TeamID: id, Name: name, Types: map[string]int{}, Zones: map[string]int{}}
	}
	result := publicMatchStats{Total: len(events), Home: makeTeam(match.HomeID, match.HomeName), Away: makeTeam(match.AwayID, match.AwayName)}
	for _, event := range events {
		if event.PitchZone != nil && strings.TrimSpace(*event.PitchZone) != "" {
			result.ZoneTagged++
		}
		id := uint(0)
		if event.TeamID != nil {
			id = *event.TeamID
		} else if event.Notes != nil && strings.HasPrefix(strings.TrimSpace(*event.Notes), "team:") {
			name := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(*event.Notes), "team:"))
			if strings.EqualFold(name, match.HomeName) {
				id = match.HomeID
			} else if strings.EqualFold(name, match.AwayName) {
				id = match.AwayID
			}
		}
		var team *publicTeamStats
		if id == match.HomeID {
			team = &result.Home
		} else if id == match.AwayID {
			team = &result.Away
		} else {
			result.Unassigned++
			continue
		}
		team.EventCount++
		team.Types[event.Type]++
		if event.PitchZone != nil {
			zone := strings.TrimSpace(*event.PitchZone)
			if zone != "" {
				team.Zones[zone]++
			}
		}
		outcome := ""
		if event.Outcome != nil {
			outcome = strings.ToLower(strings.TrimSpace(*event.Outcome))
		}
		if event.Type == "pass_completed" {
			team.CompletedPasses++
		} else if event.Type == "pass_failed" {
			team.FailedPasses++
		} else if event.Type == "pass" {
			switch outcome {
			case "completed", "successful", "success":
				team.CompletedPasses++
			case "incomplete", "unsuccessful", "failed":
				team.FailedPasses++
			default:
				team.UnknownPasses++
			}
		}
	}
	return result
}
func PublicFootballCatalog(c *fiber.Ctx) error {
	type clubRow struct {
		Discipline       string `json:"discipline"`
		ID               uint   `json:"id"`
		Name             string `json:"name"`
		Country          string `json:"country"`
		TeamType         string `json:"team_type"`
		IsExternal       bool   `json:"is_external"`
		OrganisationKind string `json:"organisation_kind"`
		LeagueIDs        []uint `gorm:"-" json:"league_ids"`
	}
	type leagueRow struct {
		Discipline         string          `json:"discipline"`
		GameSettings       json.RawMessage `json:"game_settings"`
		ID                 uint            `json:"id"`
		Name               string          `json:"name"`
		Country            string          `json:"country"`
		CompetitionType    string          `json:"competition_type"`
		CompetitionFormat  string          `json:"competition_format"`
		LatestSeasonID     *uint           `json:"latest_season_id"`
		LatestSeasonName   *string         `json:"latest_season_name"`
		LatestSeasonFormat *string         `json:"latest_season_format"`
	}
	clubs := []clubRow{}
	leagues := []leagueRow{}
	if err := database.DB.Table("clubs c").Select("c.id,c.discipline,c.name,c.country,c.team_type,c.is_external,COALESCE(o.kind,'') AS organisation_kind").Joins("LEFT JOIN organisations o ON o.id=c.organisation_id").Where("c.deleted_at IS NULL").Order("c.name,c.id").Scan(&clubs).Error; err != nil {
		return academyWriteError(err)
	}
	links := []struct {
		ClubID   uint
		LeagueID uint
	}{}
	if err := database.DB.Table("club_leagues cl").Select("cl.club_id,cl.league_id").Joins("JOIN leagues l ON l.id=cl.league_id AND l.deleted_at IS NULL").Scan(&links).Error; err != nil {
		return academyWriteError(err)
	}
	memberships := map[uint][]uint{}
	for _, link := range links {
		memberships[link.ClubID] = append(memberships[link.ClubID], link.LeagueID)
	}
	for i := range clubs {
		clubs[i].LeagueIDs = append([]uint{}, memberships[clubs[i].ID]...)
	}
	if err := database.DB.Table("leagues l").Select(`l.id,l.discipline,l.game_settings,l.name,l.country,l.competition_type,l.competition_format,s.id AS latest_season_id,s.name AS latest_season_name,s.competition_format AS latest_season_format`).Joins("LEFT JOIN LATERAL (SELECT id,name,competition_format FROM competition_seasons WHERE league_id=l.id ORDER BY starts_on DESC,id DESC LIMIT 1) s ON true").Where("l.deleted_at IS NULL").Order("l.name,l.id").Scan(&leagues).Error; err != nil {
		return academyWriteError(err)
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(fiber.Map{"clubs": clubs, "leagues": leagues})
}
