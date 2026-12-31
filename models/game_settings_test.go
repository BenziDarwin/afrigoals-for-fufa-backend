package models

import "testing"

func TestGameSettingsPresets(t *testing.T) {
	f := DefaultGameSettings("futsal")
	if f.StartingPlayers != 5 || f.PeriodMinutes != 20 || !f.RollingSubstitutions || !f.StoppedClock || f.PitchLengthM != 40 || f.PitchWidthM != 20 {
		t.Fatal("incorrect futsal preset")
	}
	if err := f.Validate(); err != nil {
		t.Fatal(err)
	}
	football := GameSettings{}.Effective("football")
	if football.StartingPlayers != 11 || football.PeriodMinutes != 45 || football.RollingSubstitutions {
		t.Fatal("legacy football defaults changed")
	}
	custom := f
	custom.StartingPlayers = 6
	if custom.Effective("futsal").StartingPlayers != 6 {
		t.Fatal("custom team size lost")
	}
	for _, bad := range []GameSettings{{}, {StartingPlayers: 12}, {StartingPlayers: 5, PeriodMinutes: 20, Periods: 2, MaximumSubstitutes: 9, PitchLengthM: 20, PitchWidthM: 40}} {
		if bad.Validate() == nil {
			t.Fatal("invalid settings accepted")
		}
	}
}
