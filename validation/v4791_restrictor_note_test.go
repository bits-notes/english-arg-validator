package validation

import (
	"encoding/json"
	"os"
	"testing"
)

func TestV4791BracketedRestrictorNote(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4791_relative_restrictor.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Name, Text string
		Valid      bool
	}
	if err = json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, tc := range rows {
		t.Run(tc.Name, func(t *testing.T) {
			report, result := CheckEntailmentGate(tc.Text)
			if result.Passed != tc.Valid {
				t.Fatal(result.Message)
			}
			found := false
			for _, s := range report.Steps {
				for _, note := range s.Notes {
					if note.ID == "note.bracketed_restrictor_scope" {
						found = true
						if !s.Passed || note.Why != v479BracketedRestrictorNoteText {
							t.Errorf("unexpected note: %+v", note)
						}
					}
				}
			}
			want := tc.Name == "indef2-1" || tc.Name == "singer-step-2"
			if found != want {
				t.Errorf("note=%v want %v", found, want)
			}
		})
	}
}

func TestV4791BracketedRestrictorEscapeBoundary(t *testing.T) {
	p := allStrictRules()
	for _, tc := range []struct {
		raw  string
		want bool
	}{
		{"(Alice sees a child) is happy", true},
		{"((Alice sees a child) and (Bob is happy)) is happy", true},
		{"(Alice sees a child) (Bob is happy) is happy", false},
		{"Alice (sees a child) is happy", false},
		{"(Alice sees a child) near the garden is happy", false},
		{"(Alice sees a child is happy", false},
		{"(Alice sees a child)", false},
	} {
		if _, ok := p.v479RestrictorGroup(tc.raw); ok != tc.want {
			t.Errorf("%q: escape=%v", tc.raw, ok)
		}
		if _, ok := p.v479BracketedRestrictorNote("Every situation in which " + tc.raw); ok != tc.want {
			t.Errorf("%q: note=%v", tc.raw, ok)
		}
	}
}
