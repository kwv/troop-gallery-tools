package matcher

import "testing"

func TestNormalize(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Hello World", "helloworld"},
		{"STL After Dark - Venturing Lock In", "stlafterdarkventuringlockin"},
		{"Summer Camp 2026", "summercamp2026"},
		{"I-Lab Meeting", "ilabmeeting"},
		{"Andy's Eagle Project", "andyseagleproject"},
	}

	for _, tt := range tests {
		if got := Normalize(tt.input); got != tt.want {
			t.Errorf("Normalize(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestFuzzyMatch_ExactMatch(t *testing.T) {
	candidates := []string{"Summer Camp", "Fall Campout", "Spring Hike"}
	m := FuzzyMatch("Summer Camp", candidates)

	if m.Title != "Summer Camp" {
		t.Errorf("FuzzyMatch exact: got title %q, want %q", m.Title, "Summer Camp")
	}
	if m.Score != 1.0 {
		t.Errorf("FuzzyMatch exact: got score %v, want 1.0", m.Score)
	}
}

func TestFuzzyMatch_CaseInsensitive(t *testing.T) {
	candidates := []string{"Summer Camp", "Fall Campout", "Spring Hike"}
	m := FuzzyMatch("summer camp", candidates)

	if m.Title != "Summer Camp" {
		t.Errorf("FuzzyMatch case: got title %q, want %q", m.Title, "Summer Camp")
	}
	if m.Score != 1.0 {
		t.Errorf("FuzzyMatch case: got score %v, want 1.0", m.Score)
	}
}

func TestFuzzyMatch_Substring(t *testing.T) {
	candidates := []string{"Summer Camp 2026", "Fall Campout", "Spring Hike"}
	m := FuzzyMatch("Summer Camp", candidates)

	if m.Title != "Summer Camp 2026" {
		t.Errorf("FuzzyMatch substring: got title %q, want %q", m.Title, "Summer Camp 2026")
	}
	if m.Score < 0.9 {
		t.Errorf("FuzzyMatch substring: got score %v, want >= 0.9", m.Score)
	}
}

func TestFuzzyMatch_Fuzzy(t *testing.T) {
	candidates := []string{"Advancement University", "Fall Campout", "Spring Hike"}
	m := FuzzyMatch("Advancemnt University", candidates) // typo

	if m.Title != "Advancement University" {
		t.Errorf("FuzzyMatch fuzzy: got title %q, want %q", m.Title, "Advancement University")
	}
	if m.Score < 0.8 {
		t.Errorf("FuzzyMatch fuzzy: got score %v, want >= 0.8", m.Score)
	}
}

func TestFuzzyMatch_NoMatch(t *testing.T) {
	candidates := []string{"Summer Camp", "Fall Campout", "Spring Hike"}
	m := FuzzyMatch("Completely Different Event", candidates)

	if m.Score > 0.5 {
		t.Errorf("FuzzyMatch no match: got score %v, want < 0.5", m.Score)
	}
}

func TestMatchesAboveThreshold(t *testing.T) {
	candidates := []string{"Summer Camp 2026", "Fall Campout", "Spring Hike"}

	// Should match
	m, ok := MatchesAboveThreshold("Summer Camp", candidates, 0.8)
	if !ok {
		t.Error("MatchesAboveThreshold: expected match, got none")
	}
	if m.Title != "Summer Camp 2026" {
		t.Errorf("MatchesAboveThreshold: got %q, want %q", m.Title, "Summer Camp 2026")
	}

	// Should not match
	_, ok = MatchesAboveThreshold("Random Event", candidates, 0.8)
	if ok {
		t.Error("MatchesAboveThreshold: expected no match")
	}
}
