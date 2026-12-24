package football

import "testing"

func TestRecoverySequence(t *testing.T) {
	p := func(x float64) *Point { return &Point{x, 50} }
	events := []PhaseEvent{
		{ID: 1, TeamID: 13, VideoID: 1, Period: 2, Time: 4702, Kind: "recovery", Players: []uint{6}, Start: p(10), Direction: "LEFT_TO_RIGHT"},
		{ID: 2, TeamID: 13, VideoID: 1, Period: 2, Time: 4704, Kind: "pass", Outcome: "SUCCESSFUL", Players: []uint{6, 8}, Start: p(10), End: p(30), Direction: "LEFT_TO_RIGHT"},
		{ID: 3, TeamID: 13, VideoID: 1, Period: 2, Time: 4706, Kind: "carry", Players: []uint{8}, Start: p(30), End: p(40), Direction: "LEFT_TO_RIGHT"},
		{ID: 4, TeamID: 13, VideoID: 1, Period: 2, Time: 4708, Kind: "pass", Outcome: "SUCCESSFUL", Players: []uint{8, 10}, Start: p(40), End: p(60), Direction: "LEFT_TO_RIGHT"},
		{ID: 5, TeamID: 13, VideoID: 1, Period: 2, Time: 4711, Kind: "pass", Outcome: "SUCCESSFUL", Players: []uint{10, 7}, Start: p(60), End: p(75), Direction: "LEFT_TO_RIGHT"},
		{ID: 6, TeamID: 13, VideoID: 1, Period: 2, Time: 4714, Kind: "final_third_entry", Players: []uint{7}, Start: p(75), Direction: "LEFT_TO_RIGHT"},
		{ID: 7, TeamID: 13, VideoID: 1, Period: 2, Time: 4717, Kind: "shot", Outcome: "SAVED", Players: []uint{7}, Start: p(85), Direction: "LEFT_TO_RIGHT"},
	}
	phases := GroupPhases(events, DefaultDefinitions(), DefaultPhaseDefinitions())
	if len(phases) != 1 {
		t.Fatalf("%+v", phases)
	}
	got := phases[0]
	if got.PassCount != 3 || got.CarryCount != 1 || got.Duration != 15 || len(got.Players) != 4 || got.SequenceType != "ATTACKING_TRANSITION" || got.Outcome != "SHOT_SAVED" || !got.ReachedFinalThird {
		t.Fatalf("%+v", got)
	}
	events[4].Boundary = "START"
	if len(GroupPhases(events, DefaultDefinitions(), DefaultPhaseDefinitions())) != 2 {
		t.Fatal("manual boundary ignored")
	}
	events[4].Boundary = ""
	events[4].VideoID = 2
	if len(GroupPhases(events, DefaultDefinitions(), DefaultPhaseDefinitions())) < 2 {
		t.Fatal("videos merged")
	}
}
func TestEvidenceWindow(t *testing.T) {
	a, b := EvidenceWindow("goal", 5, 18, false)
	if a != 0 || b != 18 {
		t.Fatal(a, b)
	}
	a, b = EvidenceWindow("pass_completed", 100, 0, true)
	if a != 96 || b != 105 {
		t.Fatal(a, b)
	}
}
