package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestV4793Fences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4793_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Number     int
		Text, Rule string
		Valid      bool
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, tc := range rows {
		r, v := CheckEntailmentGate(tc.Text)
		if v.Passed != tc.Valid || tc.Rule != "" && !strings.Contains(strings.Join(docRules(r), " "), tc.Rule) {
			t.Errorf("fence %d: %s / %v", tc.Number, v.Message, docRules(r))
		}
	}
}
