package models

import "fmt"

// GameSettings is shared by competitions and immutable-at-creation match snapshots.
type GameSettings struct {
	StartingPlayers      int     `json:"starting_players"`
	PeriodMinutes        int     `json:"period_minutes"`
	Periods              int     `json:"periods"`
	MaximumSubstitutes   int     `json:"maximum_substitutes"`
	RollingSubstitutions bool    `json:"rolling_substitutions"`
	StoppedClock         bool    `json:"stopped_clock"`
	PitchLengthM         float64 `json:"pitch_length_m"`
	PitchWidthM          float64 `json:"pitch_width_m"`
}

func ValidDiscipline(value string) bool { return value == "football" || value == "futsal" }
func DefaultGameSettings(discipline string) GameSettings {
	if discipline == "futsal" {
		return GameSettings{5, 20, 2, 9, true, true, 40, 20}
	}
	return GameSettings{11, 45, 2, 12, false, false, 105, 68}
}
func (s GameSettings) Validate() error {
	if s.StartingPlayers < 3 || s.StartingPlayers > 11 || s.Periods < 1 || s.Periods > 4 || s.PeriodMinutes < 1 || s.PeriodMinutes > 60 || s.MaximumSubstitutes < 0 || s.MaximumSubstitutes > 20 || s.PitchLengthM < 15 || s.PitchLengthM > 120 || s.PitchWidthM < 10 || s.PitchWidthM > 90 || s.PitchWidthM > s.PitchLengthM {
		return fmt.Errorf("provide a valid team size, periods, substitutes and playing dimensions")
	}
	return nil
}
func (s GameSettings) Effective(discipline string) GameSettings {
	if s.StartingPlayers == 0 {
		return DefaultGameSettings(discipline)
	}
	return s
}
