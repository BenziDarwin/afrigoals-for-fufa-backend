package football

import (
	"fmt"
	"math"
)

// Coordinates are stadium-fixed percentages: x left to right, y top to bottom.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}
type Definitions struct {
	PenaltyAreaRadiusM float64 `json:"penalty_area_radius_m"`
	GoalHalfWidthM     float64 `json:"goal_half_width_m"`
	Version            string  `json:"version"`
	PitchLengthM       float64 `json:"pitch_length_m"`
	PitchWidthM        float64 `json:"pitch_width_m"`
	VerifiedDimensions bool    `json:"verified_dimensions"`
	ProgressiveGainM   float64 `json:"progressive_gain_m"`
	LongPassM          float64 `json:"long_pass_m"`
	ShortPassM         float64 `json:"short_pass_m"`
	SwitchLateralM     float64 `json:"switch_lateral_m"`
	LateralToleranceM  float64 `json:"lateral_tolerance_m"`
}

// Initial operational definitions, not a claim of a universal football standard.
// Physical distances use a labelled reference pitch until dimensions are verified.
func DefaultDefinitions() Definitions {
	return Definitions{Version: "afrigoals-reference-v1", PitchLengthM: 105, PitchWidthM: 68, ProgressiveGainM: 10, LongPassM: 30, ShortPassM: 15, SwitchLateralM: 30, LateralToleranceM: 5}
}

type Geometry struct {
	DefinitionsVersion string   `json:"definitions_version"`
	DistanceM          *float64 `json:"distance_m"`
	DistanceBasis      string   `json:"distance_basis"`
	DirectionAngle     *float64 `json:"direction_angle"`
	ForwardDistanceM   *float64 `json:"forward_distance_m"`
	LateralDistanceM   *float64 `json:"lateral_distance_m"`
	Direction          *string  `json:"direction"`
	StartThird         *string  `json:"start_third"`
	EndThird           *string  `json:"end_third"`
	StartZone          *string  `json:"start_zone"`
	EndZone            *string  `json:"end_zone"`
	ProgressivePass    *bool    `json:"progressive_pass"`
	ProgressiveCarry   *bool    `json:"progressive_carry"`
	FinalThirdEntry    *bool    `json:"final_third_entry"`
	BoxEntry           *bool    `json:"box_entry"`
	SwitchOfPlay       *bool    `json:"switch_of_play"`
	PassLength         *string  `json:"pass_length"`
}

func ValidPoint(point Point) bool {
	return !math.IsNaN(point.X) && !math.IsNaN(point.Y) && !math.IsInf(point.X, 0) && !math.IsInf(point.Y, 0) && point.X >= 0 && point.X <= 100 && point.Y >= 0 && point.Y <= 100
}
func NormalizePoint(x, y, left, top, width, height float64) (Point, error) {
	if width <= 0 || height <= 0 || math.IsNaN(width) || math.IsNaN(height) {
		return Point{}, fmt.Errorf("pitch dimensions must be positive")
	}
	point := Point{X: (x - left) / width * 100, Y: (y - top) / height * 100}
	if !ValidPoint(point) {
		return Point{}, fmt.Errorf("point is outside the pitch")
	}
	return point, nil
}
func AttackingPoint(point Point, direction string) (Point, bool) {
	switch direction {
	case "LEFT_TO_RIGHT":
		return point, true
	case "RIGHT_TO_LEFT":
		return Point{100 - point.X, 100 - point.Y}, true
	default:
		return Point{}, false
	}
}
func Third(x float64) string {
	if x < 100.0/3 {
		return "defensive_third"
	}
	if x < 200.0/3 {
		return "middle_third"
	}
	return "attacking_third"
}
func Zone(point Point) string {
	third := "def"
	if point.X >= 200.0/3 {
		third = "att"
	} else if point.X >= 100.0/3 {
		third = "mid"
	}
	lane := "left"
	if point.Y >= 200.0/3 {
		lane = "right"
	} else if point.Y >= 100.0/3 {
		lane = "center"
	}
	return third + "-" + lane
}
func CanonicalAction(kind string) string {
	switch kind {
	case "pass", "pass_completed", "pass_failed", "key_pass", "progressive_pass", "long_ball", "through_ball", "switch_play":
		return "pass"
	case "cross", "successful_cross", "failed_cross":
		return "cross"
	case "possession_lost", "possession_loss":
		return "possession_loss"
	default:
		return kind
	}
}
func boolPointer(value bool) *bool { return &value }
func CalculateGeometry(kind string, start, end *Point, direction string, definitions Definitions) (Geometry, error) {
	result := Geometry{DefinitionsVersion: definitions.Version, DistanceBasis: "unavailable"}
	if definitions.PitchLengthM <= 0 || definitions.PitchWidthM <= 0 || definitions.ShortPassM < 0 || definitions.LongPassM < definitions.ShortPassM || definitions.ProgressiveGainM <= 0 || definitions.SwitchLateralM <= 0 || definitions.LateralToleranceM < 0 {
		return result, fmt.Errorf("invalid football definitions")
	}
	if start == nil {
		if end != nil {
			return result, fmt.Errorf("end position needs a start")
		}
		return result, nil
	}
	if !ValidPoint(*start) || (end != nil && !ValidPoint(*end)) {
		return result, fmt.Errorf("coordinates must be finite values from 0 to 100")
	}
	attackingStart, known := AttackingPoint(*start, direction)
	if known {
		third, zone := Third(attackingStart.X), Zone(attackingStart)
		result.StartThird = &third
		result.StartZone = &zone
	}
	if end == nil {
		return result, nil
	}
	dx, dy := (end.X-start.X)*definitions.PitchLengthM/100, (end.Y-start.Y)*definitions.PitchWidthM/100
	distance := math.Hypot(dx, dy)
	result.DistanceM = &distance
	result.DistanceBasis = "reference_pitch_estimate"
	if definitions.VerifiedDimensions {
		result.DistanceBasis = "configured_pitch_dimensions"
	}
	action := CanonicalAction(kind)
	if action == "pass" || action == "cross" {
		length := "MEDIUM"
		if distance < definitions.ShortPassM {
			length = "SHORT"
		} else if distance >= definitions.LongPassM {
			length = "LONG"
		}
		result.PassLength = &length
	}
	if !known {
		return result, nil
	}
	attackingEnd, _ := AttackingPoint(*end, direction)
	forward, lateral := (attackingEnd.X-attackingStart.X)*definitions.PitchLengthM/100, (attackingEnd.Y-attackingStart.Y)*definitions.PitchWidthM/100
	angle := math.Atan2(lateral, forward) * 180 / math.Pi
	result.ForwardDistanceM = &forward
	result.LateralDistanceM = &lateral
	result.DirectionAngle = &angle
	classification := "LATERAL"
	if forward > definitions.LateralToleranceM {
		classification = "FORWARD"
	} else if forward < -definitions.LateralToleranceM {
		classification = "BACKWARD"
	}
	result.Direction = &classification
	third, zone := Third(attackingEnd.X), Zone(attackingEnd)
	result.EndThird = &third
	result.EndZone = &zone
	startGoal := math.Hypot((100-attackingStart.X)*definitions.PitchLengthM/100, (50-attackingStart.Y)*definitions.PitchWidthM/100)
	endGoal := math.Hypot((100-attackingEnd.X)*definitions.PitchLengthM/100, (50-attackingEnd.Y)*definitions.PitchWidthM/100)
	progressive := forward > 0 && startGoal-endGoal >= definitions.ProgressiveGainM
	if action == "pass" {
		result.ProgressivePass = boolPointer(progressive)
	}
	if action == "carry" {
		result.ProgressiveCarry = boolPointer(progressive)
	}
	result.FinalThirdEntry = boolPointer(attackingStart.X < 200.0/3 && attackingEnd.X >= 200.0/3)
	inBox := func(p Point) bool {
		if definitions.PenaltyAreaRadiusM > 0 {
			return math.Hypot((100-p.X)*definitions.PitchLengthM/100, math.Max(0, math.Abs(p.Y-50)*definitions.PitchWidthM/100-definitions.GoalHalfWidthM)) <= definitions.PenaltyAreaRadiusM
		}
		return (100-p.X)*definitions.PitchLengthM/100 <= 16.5 && math.Abs(p.Y-50)*definitions.PitchWidthM/100 <= 20.16
	}
	result.BoxEntry = boolPointer(!inBox(attackingStart) && inBox(attackingEnd))
	if action == "pass" || action == "cross" {
		result.SwitchOfPlay = boolPointer(math.Abs(lateral) >= definitions.SwitchLateralM && ((attackingStart.Y < 100.0/3 && attackingEnd.Y >= 200.0/3) || (attackingEnd.Y < 100.0/3 && attackingStart.Y >= 200.0/3)))
	}
	return result, nil
}
