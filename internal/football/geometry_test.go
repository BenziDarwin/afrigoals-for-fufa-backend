package football

import (
	"math"
	"testing"
)

func TestCoordinateNormalization(t *testing.T) {
	point, err := NormalizePoint(350, 200, 100, 50, 500, 300)
	if err != nil || point.X != 50 || point.Y != 50 {
		t.Fatalf("%+v %v", point, err)
	}
	if _, err := NormalizePoint(-1, 0, 0, 0, 100, 100); err == nil {
		t.Fatal("outside point accepted")
	}
}
func TestPassGeometryAndOrientation(t *testing.T) {
	start, end := Point{10, 50}, Point{80, 50}
	result, err := CalculateGeometry("pass", &start, &end, "LEFT_TO_RIGHT", DefaultDefinitions())
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(*result.DistanceM-73.5) > 0.0001 || *result.Direction != "FORWARD" || !*result.ProgressivePass || !*result.FinalThirdEntry || *result.PassLength != "LONG" || *result.StartThird != "defensive_third" || *result.EndThird != "attacking_third" {
		t.Fatalf("incorrect pass geometry: %+v", result)
	}
	mirroredStart, mirroredEnd := Point{90, 50}, Point{20, 50}
	mirrored, _ := CalculateGeometry("pass", &mirroredStart, &mirroredEnd, "RIGHT_TO_LEFT", DefaultDefinitions())
	if *mirrored.ForwardDistanceM != *result.ForwardDistanceM || *mirrored.StartThird != *result.StartThird {
		t.Fatal("opposite direction changed football meaning")
	}
	unknown, _ := CalculateGeometry("pass", &start, &end, "UNKNOWN", DefaultDefinitions())
	if unknown.Direction != nil || unknown.ProgressivePass != nil || unknown.DistanceM == nil {
		t.Fatal("unknown direction was invented")
	}
}
func TestBoxSwitchAndMissingCoordinates(t *testing.T) {
	start, end := Point{70, 50}, Point{90, 50}
	result, _ := CalculateGeometry("carry", &start, &end, "LEFT_TO_RIGHT", DefaultDefinitions())
	if !*result.BoxEntry || !*result.ProgressiveCarry {
		t.Fatal("carry/box entry missing")
	}
	start, end = Point{50, 10}, Point{50, 90}
	result, _ = CalculateGeometry("pass", &start, &end, "LEFT_TO_RIGHT", DefaultDefinitions())
	if !*result.SwitchOfPlay || *result.Direction != "LATERAL" {
		t.Fatal("switch not classified")
	}
	empty, _ := CalculateGeometry("pass", nil, nil, "LEFT_TO_RIGHT", DefaultDefinitions())
	if empty.DistanceM != nil || empty.ProgressivePass != nil {
		t.Fatal("missing location became a measured zero")
	}
	invalid := Point{math.NaN(), 0}
	if _, err := CalculateGeometry("pass", &invalid, nil, "UNKNOWN", DefaultDefinitions()); err == nil {
		t.Fatal("NaN accepted")
	}
}
