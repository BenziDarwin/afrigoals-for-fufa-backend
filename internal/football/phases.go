package football

import (
	"sort"
	"strings"
)

// PhaseEvent uses video-relative seconds. Separate videos/periods never merge.
type PhaseEvent struct {
	ID        uint    `json:"id"`
	TeamID    uint    `json:"team_id"`
	VideoID   uint    `json:"video_id"`
	Period    int     `json:"period"`
	Time      float64 `json:"timestamp_seconds"`
	Kind      string  `json:"type"`
	Outcome   string  `json:"outcome"`
	Players   []uint  `json:"players"`
	Start     *Point  `json:"start"`
	End       *Point  `json:"end"`
	Direction string  `json:"attacking_direction"`
	Boundary  string  `json:"boundary,omitempty"`
}
type Phase struct {
	TeamID            uint    `json:"team_id"`
	VideoID           uint    `json:"video_id"`
	Period            int     `json:"period"`
	StartTime         float64 `json:"start_time"`
	EndTime           float64 `json:"end_time"`
	Duration          float64 `json:"duration"`
	EventIDs          []uint  `json:"event_ids"`
	Players           []uint  `json:"players_involved"`
	Start             *Point  `json:"start"`
	End               *Point  `json:"end"`
	PassCount         int     `json:"pass_count"`
	CarryCount        int     `json:"carry_count"`
	ProgressionM      float64 `json:"progression_distance"`
	Outcome           string  `json:"outcome"`
	SequenceType      string  `json:"sequence_type"`
	ReachedFinalThird bool    `json:"reached_final_third"`
}
type PhaseDefinitions struct {
	MaxObservedGapSeconds float64 `json:"max_observed_gap_seconds"`
	TransitionSeconds     float64 `json:"transition_seconds"`
	CounterAttackSeconds  float64 `json:"counter_attack_seconds"`
}

func DefaultPhaseDefinitions() PhaseDefinitions { return PhaseDefinitions{30, 20, 10} }

// GroupPhases is an observed-event rule engine, not measured continuous ball tracking.
// Missing tags cannot establish unobserved possession; gaps close the observed phase.
func GroupPhases(input []PhaseEvent, definitions Definitions, rules PhaseDefinitions) []Phase {
	events := append([]PhaseEvent(nil), input...)
	sort.SliceStable(events, func(i, j int) bool {
		a, b := events[i], events[j]
		if a.VideoID != b.VideoID {
			return a.VideoID < b.VideoID
		}
		if a.Period != b.Period {
			return a.Period < b.Period
		}
		if a.Time != b.Time {
			return a.Time < b.Time
		}
		return a.ID < b.ID
	})
	phases := []Phase{}
	var current *Phase
	recovery := false
	finish := func(outcome string) {
		if current == nil {
			return
		}
		current.Duration = current.EndTime - current.StartTime
		current.Outcome = outcome
		if current.SequenceType != "SET_PIECE" {
			switch {
			case recovery && current.Duration <= rules.CounterAttackSeconds && current.ReachedFinalThird:
				current.SequenceType = "COUNTER_ATTACK"
			case recovery && current.Duration <= rules.TransitionSeconds:
				current.SequenceType = "ATTACKING_TRANSITION"
			case current.ReachedFinalThird:
				current.SequenceType = "FINAL_THIRD_ATTACK"
			case current.ProgressionM > 0:
				current.SequenceType = "BUILD_UP"
			default:
				current.SequenceType = "RETAIN_AND_RECYCLE"
			}
		}
		phases = append(phases, *current)
		current = nil
	}
	for _, e := range events {
		if e.TeamID == 0 {
			finish("UNATTRIBUTED_GAP")
			continue
		}
		kind := CanonicalAction(e.Kind)
		if current != nil && (e.TeamID != current.TeamID || e.VideoID != current.VideoID || e.Period != current.Period || e.Time-current.EndTime > rules.MaxObservedGapSeconds || e.Boundary == "START" || kind == "restart") {
			finish("CONTROL_CHANGED_OR_GAP")
		}
		if current == nil {
			current = &Phase{TeamID: e.TeamID, VideoID: e.VideoID, Period: e.Period, StartTime: e.Time, EndTime: e.Time, EventIDs: []uint{}, Players: []uint{}, Start: e.Start, End: e.Start}
			recovery = kind == "recovery" || kind == "interception" || kind == "tackle"
			if kind == "corner" || kind == "free_kick" || kind == "throw_in" || kind == "goal_kick" || kind == "kick_off" || kind == "penalty" {
				current.SequenceType = "SET_PIECE"
			}
		}
		current.EndTime = e.Time
		current.EventIDs = append(current.EventIDs, e.ID)
		for _, id := range e.Players {
			found := false
			for _, existing := range current.Players {
				if id == existing {
					found = true
					break
				}
			}
			if !found && id != 0 {
				current.Players = append(current.Players, id)
			}
		}
		if e.End != nil {
			current.End = e.End
		} else if e.Start != nil {
			current.End = e.Start
		}
		if kind == "pass" {
			current.PassCount++
		}
		if kind == "carry" {
			current.CarryCount++
		}
		geometry, err := CalculateGeometry(kind, e.Start, e.End, e.Direction, definitions)
		if err == nil {
			if geometry.ForwardDistanceM != nil {
				current.ProgressionM += *geometry.ForwardDistanceM
			}
			if geometry.EndThird != nil && *geometry.EndThird == "attacking_third" {
				current.ReachedFinalThird = true
			}
			if geometry.StartThird != nil && *geometry.StartThird == "attacking_third" {
				current.ReachedFinalThird = true
			}
		}
		outcome := strings.ToUpper(e.Outcome)
		switch {
		case kind == "goal" || (kind == "shot" && outcome == "GOAL"):
			finish("GOAL")
		case kind == "shot":
			finish("SHOT_" + outcome)
		case kind == "foul" || kind == "ball_out":
			finish("STOPPAGE")
		case kind == "possession_loss" || outcome == "UNSUCCESSFUL":
			finish("LOSS")
		case e.Boundary == "END":
			finish("MANUAL_END")
		}
	}
	finish("OBSERVATION_END")
	return phases
}

type ClipWindow struct {
	Before float64 `json:"before"`
	After  float64 `json:"after"`
}

func DefaultClipWindows() map[string]ClipWindow {
	return map[string]ClipWindow{"pass": {3, 4}, "progressive_pass": {4, 5}, "carry": {3, 4}, "cross": {4, 5}, "tackle": {4, 5}, "interception": {4, 5}, "recovery": {4, 5}, "shot": {6, 8}, "goal": {10, 15}, "foul": {5, 10}}
}
func EvidenceWindow(kind string, timestamp, duration float64, progressive bool) (float64, float64) {
	key := CanonicalAction(kind)
	if progressive && key == "pass" {
		key = "progressive_pass"
	}
	window, ok := DefaultClipWindows()[key]
	if !ok {
		window = ClipWindow{4, 5}
	}
	start, end := timestamp-window.Before, timestamp+window.After
	if start < 0 {
		start = 0
	}
	if duration > 0 && end > duration {
		end = duration
	}
	return start, end
}
