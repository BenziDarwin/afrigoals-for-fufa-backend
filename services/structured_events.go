package services

import (
	"afrigoals.com/database"
	"afrigoals.com/internal/football"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"math"
	"strings"
	"time"
)

func structuredEventRequested(c *fiber.Ctx) bool {
	var request struct {
		Version int `json:"structured_version"`
	}
	return json.Unmarshal(c.Body(), &request) == nil && request.Version == 1
}

func eventGeometry(event models.AnalysisEvent, definitions ...football.Definitions) (football.Geometry, error) {
	var start, end *football.Point
	if event.StartX != nil && event.StartY != nil {
		start = &football.Point{X: *event.StartX, Y: *event.StartY}
	}
	if event.EndX != nil && event.EndY != nil {
		end = &football.Point{X: *event.EndX, Y: *event.EndY}
	}
	d := football.DefaultDefinitions()
	if len(definitions) > 0 {
		d = definitions[0]
	}
	return football.CalculateGeometry(event.Type, start, end, event.AttackingDirection, d)
}

func applyStructuredPatch(event *models.AnalysisEvent, body []byte) error {
	var patch map[string]json.RawMessage
	if json.Unmarshal(body, &patch) != nil {
		return fiber.ErrBadRequest
	}
	if first, ok := patch["receiver_player_id"]; ok {
		if second, exists := patch["secondary_player_id"]; exists {
			var a, b *uint
			if json.Unmarshal(first, &a) != nil || json.Unmarshal(second, &b) != nil || (a == nil) != (b == nil) || (a != nil && *a != *b) {
				return fiber.NewError(400, "Receiver fields disagree")
			}
		}
	}
	fields := map[string]any{"type": &event.Type, "event_type_id": &event.EventTypeID, "timestamp_seconds": &event.TimestampSeconds, "video_id": &event.VideoID, "team_id": &event.TeamID, "player_id": &event.PlayerID, "secondary_player_id": &event.SecondaryPlayerID, "receiver_player_id": &event.SecondaryPlayerID, "start_x": &event.StartX, "start_y": &event.StartY, "end_x": &event.EndX, "end_y": &event.EndY, "period": &event.Period, "attacking_direction": &event.AttackingDirection, "outcome": &event.Outcome, "notes": &event.Notes}
	for key, target := range fields {
		if value, exists := patch[key]; exists {
			if err := json.Unmarshal(value, target); err != nil {
				return fiber.NewError(400, "Invalid "+key)
			}
		}
	}
	roleForSecondary := "OPPONENT"
	switch football.CanonicalAction(event.Type) {
	case "pass", "cross":
		roleForSecondary = "RECEIVER"
		if event.Outcome != nil && *event.Outcome == "UNSUCCESSFUL" {
			var hints []struct {
				Role string `json:"role"`
			}
			if value, ok := patch["participants"]; ok && json.Unmarshal(value, &hints) == nil {
				for _, hint := range hints {
					if strings.ToUpper(hint.Role) == "OPPONENT" {
						roleForSecondary = "OPPONENT"
					}
				}
			}
		}
	case "shot":
		roleForSecondary = "GOALKEEPER"
	}
	if value, exists := patch["participants"]; exists {
		var participants []struct {
			PlayerID uint   `json:"player_id"`
			Role     string `json:"role"`
		}
		if err := json.Unmarshal(value, &participants); err != nil {
			return fiber.NewError(400, "Invalid event participants")
		}
		event.Participants = []models.EventParticipant{}
		var actor, secondary *uint
		for _, participant := range participants {
			role := strings.ToUpper(participant.Role)
			event.Participants = append(event.Participants, models.EventParticipant{PlayerID: participant.PlayerID, Role: role})
			id := participant.PlayerID
			if role == "ACTOR" {
				actor = &id
			}
			if role == roleForSecondary {
				secondary = &id
			}
		}
		if _, provided := patch["player_id"]; provided && ((event.PlayerID == nil) != (actor == nil) || (actor != nil && event.PlayerID != nil && *actor != *event.PlayerID)) {
			return fiber.NewError(400, "Actor fields disagree")
		}
		event.PlayerID = actor
		event.SecondaryPlayerID = secondary
	} else {
		changedActor := patch["player_id"] != nil
		changedSecondary := patch["secondary_player_id"] != nil || patch["receiver_player_id"] != nil || patch["type"] != nil
		participants := []models.EventParticipant{}
		for _, participant := range event.Participants {
			if changedActor && participant.Role == "ACTOR" {
				continue
			}
			if changedSecondary && (participant.Role == "RECEIVER" || participant.Role == "OPPONENT" || participant.Role == "GOALKEEPER") {
				continue
			}
			participants = append(participants, participant)
		}
		hasActor, hasSecondary := false, false
		for _, participant := range participants {
			hasActor = hasActor || participant.Role == "ACTOR"
			hasSecondary = hasSecondary || participant.Role == roleForSecondary
		}
		if event.PlayerID != nil && !hasActor {
			participants = append(participants, models.EventParticipant{PlayerID: *event.PlayerID, Role: "ACTOR"})
		}
		if event.SecondaryPlayerID != nil && !hasSecondary {
			participants = append(participants, models.EventParticipant{PlayerID: *event.SecondaryPlayerID, Role: roleForSecondary})
		}
		event.Participants = participants
	}
	return nil
}

func ListAnalysisEventRevisions(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	matchID, err := academyID(c, "match_id")
	if err != nil {
		return err
	}
	id, err := academyID(c, "id")
	if err != nil {
		return err
	}
	var match models.Match
	if err := database.DB.First(&match, matchID).Error; err != nil {
		return captureWriteError(err)
	}
	if !middleware.CanAnalyseMatch(actor, &match) {
		return fiber.ErrForbidden
	}
	rows := []models.AnalysisEventRevision{}
	if err := database.DB.Where("match_id=? AND original_event_id=?", matchID, id).Order("id DESC").Limit(100).Find(&rows).Error; err != nil {
		return captureWriteError(err)
	}
	c.Set("Cache-Control", "private, no-store")
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"revisions": rows}})
}

func validateStructuredEvent(tx *gorm.DB, event *models.AnalysisEvent, match models.Match, creating bool) error {
	if event.Type == "substitution" {
		return fiber.NewError(409, "Use the substitution control for this event")
	}
	if math.IsNaN(event.TimestampSeconds) || math.IsInf(event.TimestampSeconds, 0) || event.TimestampSeconds < 0 {
		return fiber.NewError(400, "Timestamp must be a non-negative playback time")
	}
	event.TimestampSeconds = math.Round(event.TimestampSeconds*1000) / 1000
	if event.TeamID == nil || (*event.TeamID != match.HomeClubID && *event.TeamID != match.AwayClubID) {
		return fiber.NewError(400, "Select a team playing in this match")
	}
	if event.VideoID == nil {
		return fiber.NewError(400, "Select a match video")
	}
	var video models.Video
	if err := tx.Where("id=? AND match_id=?", *event.VideoID, match.ID).First(&video).Error; err != nil {
		return fiber.NewError(400, "The video does not belong to this match")
	}
	if video.DurationSec != nil && event.TimestampSeconds > float64(*video.DurationSec)+1 {
		return fiber.NewError(400, "Timestamp is beyond the selected video")
	}
	if event.Period < 1 || event.Period > 4 {
		return fiber.NewError(400, "Select the match period")
	}
	if event.AttackingDirection == "" {
		event.AttackingDirection = "UNKNOWN"
	}
	if event.AttackingDirection != "UNKNOWN" && event.AttackingDirection != "LEFT_TO_RIGHT" && event.AttackingDirection != "RIGHT_TO_LEFT" {
		return fiber.NewError(400, "Invalid attacking direction")
	}
	action := football.CanonicalAction(event.Type)
	if strings.TrimSpace(action) == "" || len(event.Type) > 50 {
		return fiber.NewError(400, "Select an event type")
	}
	if event.EventTypeID != nil {
		var registered models.EventType
		if err := tx.First(&registered, *event.EventTypeID).Error; err != nil || registered.Value != event.Type {
			return fiber.NewError(400, "Event type and catalogue identifier disagree")
		}
	} else if !models.IsValidEventType(event.Type) {
		known := false
		switch action {
		case "carry", "recovery", "interception", "clearance", "possession_loss", "goalkeeper_control", "ball_out", "restart", "final_third_entry":
			known = true
		}
		if !known {
			var registered models.EventType
			if err := tx.Where("value=?", event.Type).First(&registered).Error; err != nil {
				return fiber.NewError(400, "Choose a registered football event type")
			}
			event.EventTypeID = &registered.ID
		}
	}
	if (event.StartX == nil) != (event.StartY == nil) || (event.EndX == nil) != (event.EndY == nil) {
		return fiber.NewError(400, "Start and end coordinates must be supplied as pairs")
	}
	if _, err := eventGeometry(*event, matchDefinitions(match)); err != nil {
		return fiber.NewError(400, err.Error())
	}
	if creating && event.StartX == nil {
		return fiber.NewError(400, "Click the event location on the pitch")
	}
	if creating && (action == "pass" || action == "carry" || action == "cross") && event.EndX == nil {
		return fiber.NewError(400, "Drag the action from its start to its end on the pitch")
	}
	if event.Outcome != nil {
		value := strings.ToUpper(strings.TrimSpace(*event.Outcome))
		event.Outcome = &value
		switch value {
		case "SUCCESSFUL", "UNSUCCESSFUL", "SAVED", "GOAL", "BLOCKED", "OFF_TARGET", "WOODWORK", "WON", "LOST", "OUT", "FOUL", "STOPPED", "UNKNOWN":
		default:
			return fiber.NewError(400, "Choose a supported outcome")
		}
	}
	if creating && (action == "pass" || action == "cross") && (event.Outcome == nil || (*event.Outcome != "SUCCESSFUL" && *event.Outcome != "UNSUCCESSFUL")) {
		return fiber.NewError(400, "Choose successful or unsuccessful")
	}
	if creating && event.PlayerID == nil {
		return fiber.NewError(400, "Select the actor")
	}
	if creating && action == "pass" && event.Outcome != nil && *event.Outcome == "SUCCESSFUL" && event.SecondaryPlayerID == nil {
		return fiber.NewError(400, "Select the successful pass receiver")
	}
	if event.PlayerID != nil && event.SecondaryPlayerID != nil && *event.PlayerID == *event.SecondaryPlayerID {
		return fiber.NewError(400, "Actor and receiver/opponent must be different players")
	}
	return validateEventParticipants(tx, event, match)
}

func validateEventParticipants(tx *gorm.DB, event *models.AnalysisEvent, match models.Match) error {
	action := football.CanonicalAction(event.Type)
	if len(event.Participants) > 20 {
		return fiber.NewError(400, "Too many participants")
	}
	ids := []uint{}
	seen := map[string]bool{}
	roles := map[string]int{}
	for _, participant := range event.Participants {
		if action == "pass" && event.Outcome != nil && *event.Outcome == "SUCCESSFUL" && participant.Role == "OPPONENT" {
			return fiber.NewError(400, "An opponent receiving control cannot be a successful pass")
		}
		switch participant.Role {
		case "ACTOR", "RECEIVER", "OPPONENT", "TACKLER", "DRIBBLER", "ASSISTER", "SHOOTER", "GOALKEEPER", "WINNER", "LOSER":
		default:
			return fiber.NewError(400, "Invalid participant role")
		}
		key := fmt.Sprintf("%s:%d", participant.Role, participant.PlayerID)
		if participant.PlayerID == 0 || seen[key] {
			return fiber.NewError(400, "Invalid or repeated participant")
		}
		seen[key] = true
		roles[participant.Role]++
		ids = append(ids, participant.PlayerID)
	}
	if roles["ACTOR"] > 1 || roles["RECEIVER"] > 1 {
		return fiber.NewError(400, "An event has one actor and one receiver")
	}
	if len(ids) == 0 {
		event.PlayerName = nil
		return nil
	}
	var players []models.Player
	if err := tx.Select("id,name,club_id,national_team_id").Where("id IN ?", ids).Find(&players).Error; err != nil {
		return err
	}
	names := map[uint]string{}
	currentTeams := map[uint]uint{}
	national := map[uint]uint{}
	for _, player := range players {
		names[player.ID] = player.Name
		if player.ClubID == match.HomeClubID || player.ClubID == match.AwayClubID {
			currentTeams[player.ID] = player.ClubID
		}
		if player.NationalTeamID != nil {
			national[player.ID] = *player.NationalTeamID
		}
	}
	var historic []struct {
		PlayerID uint
		ClubID   uint
	}
	if err := tx.Raw(`SELECT lp.player_id,f.club_id FROM lineup_players lp JOIN formations f ON f.id=lp.formation_id WHERE f.match_id=? AND f.deleted_at IS NULL AND lp.deleted_at IS NULL AND lp.player_id IN ? UNION SELECT sp.player_id,f.club_id FROM substitutes sp JOIN formations f ON f.id=sp.formation_id WHERE f.match_id=? AND f.deleted_at IS NULL AND sp.deleted_at IS NULL AND sp.player_id IN ?`, match.ID, ids, match.ID, ids).Scan(&historic).Error; err != nil {
		return err
	}
	historical := map[uint]uint{}
	for _, entry := range historic {
		if old, exists := historical[entry.PlayerID]; exists && old != entry.ClubID {
			return fiber.NewError(409, "Resolve the player's conflicting match lineups first")
		}
		historical[entry.PlayerID] = entry.ClubID
	}
	var callups []struct {
		PlayerID uint
		TeamID   uint
	}
	if err := tx.Table("national_callups").Select("player_id,team_id").Where("player_id IN ? AND team_id IN ? AND withdrawn_at IS NULL", ids, []uint{match.HomeClubID, match.AwayClubID}).Scan(&callups).Error; err != nil {
		return err
	}
	for _, callup := range callups {
		if national[callup.PlayerID] == callup.TeamID && currentTeams[callup.PlayerID] == 0 {
			currentTeams[callup.PlayerID] = callup.TeamID
		}
	}
	for _, participant := range event.Participants {
		team := historical[participant.PlayerID]
		if team == 0 {
			team = currentTeams[participant.PlayerID]
		}
		if names[participant.PlayerID] == "" || team == 0 {
			return fiber.NewError(400, "A participant is not in this match's recorded or current squad")
		}
		opponent := participant.Role == "OPPONENT" || participant.Role == "GOALKEEPER" || participant.Role == "LOSER" || (action == "tackle" && participant.Role == "DRIBBLER") || (action == "dribble" && participant.Role == "TACKLER")
		if opponent == (team == *event.TeamID) {
			return fiber.NewError(400, "A participant's team does not match their event role")
		}
	}
	event.PlayerName = nil
	if event.PlayerID != nil {
		value := names[*event.PlayerID]
		event.PlayerName = &value
	}
	return nil
}

func eventSnapshot(event models.AnalysisEvent) (models.JSONB, error) {
	body, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}
	var snapshot models.JSONB
	err = json.Unmarshal(body, &snapshot)
	return snapshot, err
}
func appendEventRevision(tx *gorm.DB, event models.AnalysisEvent, before *models.AnalysisEvent, actor uint, action, reason string) error {
	revision := models.AnalysisEventRevision{EventID: &event.ID, OriginalEventID: event.ID, MatchID: event.MatchID, Revision: event.Revision, Action: action, ChangedBy: actor, Reason: reason}
	if before != nil {
		var err error
		revision.BeforeSnapshot, err = eventSnapshot(*before)
		if err != nil {
			return err
		}
	}
	if action != "DELETE" {
		var err error
		revision.AfterSnapshot, err = eventSnapshot(event)
		if err != nil {
			return err
		}
	}
	return tx.Create(&revision).Error
}

// SaveAnalysisEventRoute dispatches analysis-event writes: bodies flagged with
// structured_version=1 use the spatial collection engine, everything else keeps
// the legacy handlers so existing tagging and AI features are unaffected.
func SaveAnalysisEventRoute(c *fiber.Ctx) error {
	if structuredEventRequested(c) {
		return SaveStructuredAnalysisEvent(c)
	}
	if c.Method() == fiber.MethodPost {
		return CreateAnalysisEvent(c)
	}
	return UpdateAnalysisEvent(c)
}

// sameStructuredFacts reports whether an existing event records the same
// football facts as a freshly submitted one (used for retry de-duplication).
func sameStructuredFacts(existing models.AnalysisEvent, candidate models.AnalysisEvent) bool {
	samePtr := func(a, b *uint) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }
	sameF := func(a, b *float64) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }
	sameS := func(a, b *string) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }
	return existing.Type == candidate.Type &&
		existing.TimestampSeconds == candidate.TimestampSeconds &&
		samePtr(existing.VideoID, candidate.VideoID) &&
		samePtr(existing.TeamID, candidate.TeamID) &&
		samePtr(existing.PlayerID, candidate.PlayerID) &&
		samePtr(existing.SecondaryPlayerID, candidate.SecondaryPlayerID) &&
		sameF(existing.StartX, candidate.StartX) && sameF(existing.StartY, candidate.StartY) &&
		sameF(existing.EndX, candidate.EndX) && sameF(existing.EndY, candidate.EndY) &&
		existing.Period == candidate.Period &&
		existing.AttackingDirection == candidate.AttackingDirection &&
		sameS(existing.Outcome, candidate.Outcome)
}

func SaveStructuredAnalysisEvent(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	matchID, err := academyID(c, "match_id")
	if err != nil {
		return err
	}
	var event models.AnalysisEvent
	var geometry football.Geometry
	duplicate := false
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var match models.Match
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&match, matchID).Error; err != nil {
			return err
		}
		if !middleware.CanAnalyseMatch(actor, &match) {
			return fiber.ErrForbidden
		}
		var aiCandidate *models.AIPassCandidate
		if candidateID, ok := c.Locals("ai_pass_candidate_id").(uint); ok {
			var candidate models.AIPassCandidate
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND match_id=?", candidateID, matchID).First(&candidate).Error; err != nil {
				return err
			}
			var review struct {
				Expected int `json:"expected_candidate_revision"`
			}
			if json.Unmarshal(c.Body(), &review) != nil {
				return fiber.ErrBadRequest
			}
			if candidate.Status != "PENDING" || candidate.Revision != review.Expected {
				return fiber.NewError(409, "This suggestion has already changed. Refresh the queue")
			}
			aiCandidate = &candidate
		}
		var before *models.AnalysisEvent
		creating := c.Params("id") == ""
		if creating && aiCandidate == nil {
			var request struct {
				ClientEventID *string `json:"client_event_id"`
			}
			if json.Unmarshal(c.Body(), &request) != nil {
				return fiber.ErrBadRequest
			}
			if request.ClientEventID != nil {
				parsed, err := uuid.Parse(*request.ClientEventID)
				if err != nil || parsed == uuid.Nil {
					return fiber.NewError(400, "Invalid client event identifier")
				}
				key := parsed.String()
				var canonical map[string]any
				if json.Unmarshal(c.Body(), &canonical) != nil {
					return fiber.ErrBadRequest
				}
				body, _ := json.Marshal(canonical)
				sum := sha256.Sum256(body)
				hash := hex.EncodeToString(sum[:])
				var previous models.AnalysisEvent
				result := tx.Preload("Participants").Where("match_id=? AND created_by=? AND client_event_id=?", matchID, actor.ID, key).Limit(1).Find(&previous)
				if result.Error != nil {
					return result.Error
				}
				if previous.ID != 0 {
					if previous.ClientPayloadHash == nil || *previous.ClientPayloadHash != hash {
						return fiber.NewError(409, "This capture identifier was already used for different facts")
					}
					event = previous
					duplicate = true
					geometry, _ = eventGeometry(event, matchDefinitions(match))
					return nil
				}
				event.ClientEventID = &key
				event.ClientPayloadHash = &hash
			}
		}
		if !creating {
			id, e := academyID(c, "id")
			if e != nil {
				return e
			}
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Participants").Where("match_id=? AND id=?", matchID, id).First(&event).Error; err != nil {
				return err
			}
			if event.Type == "substitution" {
				return fiber.NewError(409, "Use the substitution control to correct this event")
			}
			var request struct {
				ExpectedRevision *int `json:"expected_revision"`
			}
			if json.Unmarshal(c.Body(), &request) != nil {
				return fiber.ErrBadRequest
			}
			if request.ExpectedRevision != nil && *request.ExpectedRevision != event.Revision {
				return fiber.NewError(409, "Event changed. Reload before saving this correction")
			}
			body, err := json.Marshal(event)
			if err != nil {
				return err
			}
			var saved models.AnalysisEvent
			if err := json.Unmarshal(body, &saved); err != nil {
				return err
			}
			before = &saved
		} else {
			event.MatchID = matchID
			event.CreatedBy = actor.ID
			event.Source = "ANALYST"
			confidence := 1.0
			event.ConfidenceScore = &confidence
		}
		if err := applyStructuredPatch(&event, c.Body()); err != nil {
			return err
		}
		if err := validateStructuredEvent(tx, &event, match, creating); err != nil {
			return err
		}
		if aiCandidate != nil {
			if event.VideoID == nil || *event.VideoID != aiCandidate.VideoID || football.CanonicalAction(event.Type) != "pass" {
				return fiber.NewError(400, "Confirm this pass on its original video")
			}
			var duplicates int64
			if err := tx.Model(&models.AnalysisEvent{}).Where("match_id=? AND video_id=? AND type IN ? AND team_id=? AND player_id=? AND secondary_player_id=? AND ABS(timestamp_seconds-?)<0.25", matchID, event.VideoID, []string{"pass", "pass_completed"}, event.TeamID, event.PlayerID, event.SecondaryPlayerID, event.TimestampSeconds).Count(&duplicates).Error; err != nil {
				return err
			}
			if duplicates > 0 {
				return fiber.NewError(409, "A pass with these players already exists at this time. Reject this duplicate suggestion")
			}
			event.Source = "AI_CONFIRMED"
			event.ConfidenceScore = aiCandidate.Confidence
		}
		derived, deriveErr := eventGeometry(event, matchDefinitions(match))
		if deriveErr != nil {
			return deriveErr
		}
		if creating && aiCandidate == nil && event.ClientEventID == nil {
			// A retried save (for example after a dropped response) must not
			// create a second copy of the same action from the same analyst.
			var recent []models.AnalysisEvent
			if err := tx.Preload("Participants").Where("match_id=? AND created_by=? AND structured_version=1 AND created_at>?", matchID, actor.ID, time.Now().Add(-5*time.Minute)).Order("id DESC").Limit(50).Find(&recent).Error; err != nil {
				return err
			}
			for _, existing := range recent {
				if sameStructuredFacts(existing, event) {
					event = existing
					duplicate = true
					geometry, _ = eventGeometry(event, matchDefinitions(match))
					return nil
				}
			}
		}
		event.PitchZone = derived.StartZone
		event.StructuredVersion = 1
		event.UpdatedBy = &actor.ID
		event.Revision++
		participants := event.Participants
		event.Participants = nil
		if creating {
			if err := tx.Omit("Participants").Create(&event).Error; err != nil {
				return err
			}
		} else {
			values := map[string]any{"structured_version": 1, "type": event.Type, "video_id": event.VideoID, "event_type_id": event.EventTypeID, "timestamp_seconds": event.TimestampSeconds, "team_id": event.TeamID, "player_id": event.PlayerID, "secondary_player_id": event.SecondaryPlayerID, "player_name": event.PlayerName, "start_x": event.StartX, "start_y": event.StartY, "end_x": event.EndX, "end_y": event.EndY, "period": event.Period, "attacking_direction": event.AttackingDirection, "pitch_zone": event.PitchZone, "outcome": event.Outcome, "notes": event.Notes, "updated_by": actor.ID, "revision": event.Revision}
			if err := tx.Model(&models.AnalysisEvent{}).Where("id=?", event.ID).Updates(values).Error; err != nil {
				return err
			}
			if err := tx.Where("event_id=?", event.ID).Delete(&models.EventParticipant{}).Error; err != nil {
				return err
			}
		}
		for _, participant := range participants {
			participant.ID = 0
			participant.EventID = event.ID
			if err := tx.Create(&participant).Error; err != nil {
				return err
			}
			event.Participants = append(event.Participants, participant)
		}
		if !creating {
			if err := tx.Model(&models.AnalysisEventStats{}).Where("analysis_event_id=?", event.ID).Updates(map[string]any{"player_id": event.PlayerID, "player_name": event.PlayerName}).Error; err != nil {
				return err
			}
		}
		action := "UPDATE"
		if creating {
			action = "CREATE"
		}
		var reason struct {
			Reason string `json:"correction_reason"`
		}
		_ = json.Unmarshal(c.Body(), &reason)
		if len(reason.Reason) > 1000 {
			return fiber.ErrBadRequest
		}
		if err := appendEventRevision(tx, event, before, actor.ID, action, reason.Reason); err != nil {
			return err
		}
		geometry, _ = eventGeometry(event, matchDefinitions(match))
		if err := queueAutomaticEvidence(tx, event); err != nil {
			return err
		}
		if err := rebuildEventPhases(tx, matchID); err != nil {
			return err
		}
		event.Participants = nil
		if err := tx.Preload("Participants").First(&event, event.ID).Error; err != nil {
			return err
		}
		if aiCandidate != nil {
			facts, err := eventSnapshot(event)
			if err != nil {
				return err
			}
			edited := false
			for key, actual := range map[string]any{"timestamp_seconds": event.TimestampSeconds, "start_x": event.StartX, "start_y": event.StartY, "end_x": event.EndX, "end_y": event.EndY} {
				raw, _ := json.Marshal(actual)
				var value any
				_ = json.Unmarshal(raw, &value)
				if aiCandidate.Proposal[key] != value {
					edited = true
				}
			}
			status := "ACCEPTED"
			if edited {
				status = "EDITED"
			}
			if err := tx.Model(aiCandidate).Updates(map[string]any{"status": status, "revision": aiCandidate.Revision + 1, "event_id": event.ID, "reviewed_by": actor.ID, "reviewed_at": time.Now(), "final_facts": facts}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return captureWriteError(err)
	}
	status := 200
	if c.Params("id") == "" && !duplicate {
		status = 201
	}
	return c.Status(status).JSON(fiber.Map{"success": true, "data": fiber.Map{"event": event, "geometry": geometry}})
}

func captureWriteError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && (pg.Code == "42P01" || pg.Code == "42703") {
		return fiber.NewError(503, "Database upgrade required. Apply API migrations through 000032 before using Data Capture.")
	}
	var httpError *fiber.Error
	if errors.As(err, &httpError) {
		return err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.ErrNotFound
	}
	return fiber.NewError(500, "Could not save or load match capture data")
}
