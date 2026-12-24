package middleware

import "testing"

func TestNestedPlayerPrivacy(t *testing.T) {
	own := map[string]any{"ID": float64(7), "date_of_birth": "2008-01-01", "photo_url": "private"}
	other := map[string]any{"ID": float64(8), "date_of_birth": "2008-02-01", "photo_url": "private"}
	unknown := map[string]any{"date_of_birth": "2008-03-01"}
	response := map[string]any{"club": map[string]any{"Players": []any{own, other}}, "unknown": unknown}
	if !redactPlayerIdentity(response, func(id uint) bool { return id == 7 }) {
		t.Fatal("nested response was not redacted")
	}
	if own["date_of_birth"] != "2008-01-01" {
		t.Fatal("authorised date was removed")
	}
	if _, ok := other["date_of_birth"]; ok {
		t.Fatal("foreign private date disclosed")
	}
	if _, ok := other["photo_url"]; ok {
		t.Fatal("foreign photo disclosed")
	}
	if _, ok := unknown["date_of_birth"]; ok {
		t.Fatal("unidentified private date disclosed")
	}
}
