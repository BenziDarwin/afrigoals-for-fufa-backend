package services

import (
	"afrigoals.com/database"
	"afrigoals.com/internal/football"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"strconv"
	"strings"
)

func phaseInputs(events []models.AnalysisEvent) []football.PhaseEvent {
	input := []football.PhaseEvent{}
	for _, event := range events {
		if event.StructuredVersion != 1 {
			continue
		}
		e := football.PhaseEvent{ID: event.ID, Time: event.TimestampSeconds, Kind: event.Type, Period: event.Period, Direction: event.AttackingDirection, Boundary: event.PossessionBoundary}
		if event.TeamID != nil {
			e.TeamID = *event.TeamID
		}
		if event.VideoID != nil {
			e.VideoID = *event.VideoID
		}
		if event.Outcome != nil {
			e.Outcome = *event.Outcome
		}
		if event.StartX != nil && event.StartY != nil {
			e.Start = &football.Point{X: *event.StartX, Y: *event.StartY}
		}
		if event.EndX != nil && event.EndY != nil {
			e.End = &football.Point{X: *event.EndX, Y: *event.EndY}
		}
		for _, p := range event.Participants {
			if p.Role != "OPPONENT" && p.Role != "GOALKEEPER" && p.Role != "LOSER" {
				e.Players = append(e.Players, p.PlayerID)
			}
		}
		input = append(input, e)
	}
	return input
}

// Caller holds the match row lock, serialising rebuilds with event corrections.
func rebuildEventPhases(tx *gorm.DB, matchID uint) error {
	var match models.Match
	if err := tx.First(&match, matchID).Error; err != nil {
		return err
	}
	var events []models.AnalysisEvent
	if err := tx.Preload("Participants").Where("match_id=?", matchID).Find(&events).Error; err != nil {
		return err
	}
	phases := football.GroupPhases(phaseInputs(events), matchDefinitions(match), football.DefaultPhaseDefinitions())
	var stored []struct {
		StartEventID uint
		FactsHash    string
	}
	if err := tx.Table("possessions").Select("start_event_id,facts_hash").Where("match_id=?", matchID).Scan(&stored).Error; err != nil {
		return err
	}
	hashes := map[uint]string{}
	for _, row := range stored {
		hashes[row.StartEventID] = row.FactsHash
	}
	revisions := map[uint]int{}
	for _, e := range events {
		revisions[e.ID] = e.Revision
	}
	anchors := []uint{}
	for _, p := range phases {
		startID, endID := p.EventIDs[0], p.EventIDs[len(p.EventIDs)-1]
		anchors = append(anchors, startID)
		versions := []int{}
		for _, id := range p.EventIDs {
			versions = append(versions, revisions[id])
		}
		body, _ := json.Marshal(struct {
			Phase     football.Phase
			Revisions []int
		}{p, versions})
		sum := sha256.Sum256(body)
		hash := hex.EncodeToString(sum[:])
		if hashes[startID] == hash {
			continue
		}

		var possessionID uint
		var videoID any
		if p.VideoID != 0 {
			videoID = p.VideoID
		}
		if err := tx.Raw(`INSERT INTO possessions(match_id,team_id,video_id,period,start_time,end_time,start_event_id,end_event_id,outcome,duration) VALUES(?,?,?,?,?,?,?,?,?,?) ON CONFLICT(start_event_id) DO UPDATE SET team_id=excluded.team_id,video_id=excluded.video_id,period=excluded.period,start_time=excluded.start_time,end_time=excluded.end_time,end_event_id=excluded.end_event_id,outcome=excluded.outcome,duration=excluded.duration RETURNING id`, matchID, p.TeamID, videoID, p.Period, p.StartTime, p.EndTime, startID, endID, p.Outcome, p.Duration).Scan(&possessionID).Error; err != nil {
			return err
		}
		var sx, sy, ex, ey any
		if p.Start != nil {
			sx, sy = p.Start.X, p.Start.Y
		}
		if p.End != nil {
			ex, ey = p.End.X, p.End.Y
		}
		players, _ := json.Marshal(p.Players)
		var sequenceID uint
		if err := tx.Raw(`INSERT INTO sequences(match_id,possession_id,team_id,start_event_id,start_time,end_time,duration,start_x,start_y,end_x,end_y,event_count,pass_count,carry_count,players_involved,progression_distance,outcome,sequence_type,reached_final_third) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?::jsonb,?,?,?,?) ON CONFLICT(start_event_id) DO UPDATE SET possession_id=excluded.possession_id,team_id=excluded.team_id,start_time=excluded.start_time,end_time=excluded.end_time,duration=excluded.duration,start_x=excluded.start_x,start_y=excluded.start_y,end_x=excluded.end_x,end_y=excluded.end_y,event_count=excluded.event_count,pass_count=excluded.pass_count,carry_count=excluded.carry_count,players_involved=excluded.players_involved,progression_distance=excluded.progression_distance,outcome=excluded.outcome,sequence_type=excluded.sequence_type,reached_final_third=excluded.reached_final_third,review_status='PENDING',review_notes='',reviewed_by=NULL RETURNING id`, matchID, possessionID, p.TeamID, startID, p.StartTime, p.EndTime, p.Duration, sx, sy, ex, ey, len(p.EventIDs), p.PassCount, p.CarryCount, string(players), p.ProgressionM, p.Outcome, p.SequenceType, p.ReachedFinalThird).Scan(&sequenceID).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE possessions SET facts_hash=? WHERE id=?", hash, possessionID).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.AnalysisEvent{}).Where("id IN ?", p.EventIDs).Updates(map[string]any{"possession_id": possessionID, "sequence_id": sequenceID}).Error; err != nil {
			return err
		}
	}
	stale := tx.Table("possessions").Where("match_id=?", matchID)
	if len(anchors) > 0 {
		stale = stale.Where("start_event_id NOT IN ?", anchors)
	}
	return stale.Delete(nil).Error
}

// Scope is enforced by the existing MatchWorkspaceAccess middleware. Team-bound
// readers additionally receive only their own team's facts, never opponent reports.
func behaviourTeamScope(c *fiber.Ctx, query *gorm.DB) *gorm.DB {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return query.Where("1=0")
	}

	matchID, e := academyID(c, "match_id")
	if e != nil {
		return query.Where("1=0")
	}
	var match models.Match
	if database.DB.First(&match, matchID).Error != nil {
		return query.Where("1=0")
	}
	if !middleware.CanAnalyseMatch(actor, &match) {
		teams := []uint{}
		for _, id := range []uint{match.HomeClubID, match.AwayClubID} {
			if canReadDistributedTeamMatchReport(actor, id, match.ID) {
				teams = append(teams, id)
			}
		}
		query = query.Where("team_id IN ?", teams)
	}
	if raw := c.Query("team_id"); raw != "" {
		if id, err := strconv.ParseUint(raw, 10, 64); err == nil && id > 0 {
			return query.Where("team_id=?", id)
		}
		return query.Where("1=0")
	}
	return query
}

func canReadDistributedTeamMatchReport(user *models.User, clubID, matchID uint) bool {
	if user == nil || clubID == 0 || matchID == 0 {
		return false
	}
	var match models.Match
	if database.DB.First(&match, matchID).Error != nil ||
		(clubID != match.HomeClubID && clubID != match.AwayClubID) {
		return false
	}
	var report models.TeamMatchReport
	if database.DB.Where("match_id=? AND club_id=? AND status=?", matchID, clubID, models.ReportReviewDistributed).First(&report).Error != nil {
		return false
	}
	switch user.Role {
	case models.AfrigoalsAdmin:
		return true
	case models.DataAnalyst:
		return middleware.CanAnalyseMatch(user, &match)
	case models.Coach:
		return middleware.HasScopedRole(user, []models.UserRole{models.Coach}, middleware.RecordScope{ClubID: clubID})
	case models.ClubManager, models.LeagueAdmin:
		return middleware.CanManageClub(user, clubID)
	default:
		return false
	}
}

func ListObservedPhases(c *fiber.Ctx) error {
	matchID, err := academyID(c, "match_id")
	if err != nil {
		return err
	}
	table := "possessions"
	if strings.HasSuffix(c.Path(), "sequences") {
		table = "sequences"
	}
	var rows []map[string]any
	err = behaviourTeamScope(c, database.DB.Table(table).Where("match_id=?", matchID)).Order("start_time,id").Find(&rows).Error
	if err != nil {
		return captureWriteError(err)
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(fiber.Map{"data": rows, "basis": "observed_event_rules", "definitions": football.DefaultPhaseDefinitions()})
}

type behaviourFact struct {
	Event    models.AnalysisEvent `json:"event"`
	Geometry football.Geometry    `json:"geometry"`
}

func GetTeamBehaviour(c *fiber.Ctx) error {
	matchID, err := academyID(c, "match_id")
	if err != nil {
		return err
	}
	var match models.Match
	if err := database.DB.First(&match, matchID).Error; err != nil {
		return academyWriteError(err)
	}
	var events []models.AnalysisEvent
	query := behaviourTeamScope(c, database.DB.Where("match_id=?", matchID))
	if raw := c.Query("period"); raw != "" {
		query = query.Where("period=?", raw)
	}
	if raw := c.Query("video_id"); raw != "" {
		query = query.Where("video_id=?", raw)
	}
	for _, filter := range []struct{ key, op string }{{"from", ">="}, {"to", "<="}} {
		if raw := c.Query(filter.key); raw != "" {
			value, e := strconv.ParseFloat(raw, 64)
			if e != nil || value < 0 {
				return fiber.ErrBadRequest
			}
			query = query.Where("timestamp_seconds "+filter.op+" ?", value)
		}
	}
	if err := query.Preload("Participants").Order("timestamp_seconds,id").Find(&events).Error; err != nil {
		return captureWriteError(err)
	}
	facts := []behaviourFact{}
	metrics := map[string][]uint{}
	network := map[string]int{}
	legacy := 0
	add := func(key string, id uint) { metrics[key] = append(metrics[key], id) }
	playerFilter, _ := strconv.ParseUint(c.Query("player_id"), 10, 64)
	for _, event := range events {
		if event.StructuredVersion != 1 {
			legacy++
			continue
		}
		if playerFilter > 0 {
			involved := false
			for _, p := range event.Participants {
				if p.PlayerID == uint(playerFilter) {
					involved = true
				}
			}
			if !involved {
				continue
			}
		}
		geometry, e := eventGeometry(event, matchDefinitions(match))
		if e != nil {
			continue
		}
		facts = append(facts, behaviourFact{event, geometry})
		kind := football.CanonicalAction(event.Type)
		add(kind, event.ID)
		success := event.Outcome != nil && *event.Outcome == "SUCCESSFUL"
		if kind == "pass" {
			if success {
				add("successful_pass", event.ID)
			} else if event.Outcome != nil && *event.Outcome == "UNSUCCESSFUL" {
				add("unsuccessful_pass", event.ID)
			}
			if geometry.Direction != nil {
				add(strings.ToLower(*geometry.Direction)+"_pass", event.ID)
			}
			if geometry.PassLength != nil {
				add(strings.ToLower(*geometry.PassLength)+"_pass", event.ID)
			}
			if success && event.PlayerID != nil && event.SecondaryPlayerID != nil {
				network[fmt.Sprintf("%d:%d", *event.PlayerID, *event.SecondaryPlayerID)]++
			}
		}
		for key, value := range map[string]*bool{"progressive_pass": geometry.ProgressivePass, "progressive_carry": geometry.ProgressiveCarry, "final_third_entry": geometry.FinalThirdEntry, "box_entry": geometry.BoxEntry, "switch_of_play": geometry.SwitchOfPlay} {
			if value != nil && *value {
				add(key, event.ID)
			}
		}
		if geometry.StartThird != nil && (kind == "recovery" || kind == "interception" || kind == "possession_loss") {
			add(kind+"_"+*geometry.StartThird, event.ID)
		}
		if geometry.ForwardDistanceM != nil && *geometry.ForwardDistanceM > 0 && geometry.EndZone != nil {
			parts := strings.Split(*geometry.EndZone, "-")
			add("progression_"+parts[len(parts)-1], event.ID)
		}
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(fiber.Map{"data": fiber.Map{"events": facts, "metrics": metrics, "pass_network": network, "phases": football.GroupPhases(phaseInputs(events), matchDefinitions(match), football.DefaultPhaseDefinitions()), "legacy_events_without_geometry": legacy, "definitions": matchDefinitions(match), "basis": "observed_event_rules; durations cover tagged actions, not continuous possession"}})
}
