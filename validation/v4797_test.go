package validation

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestV4797Fences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4797_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Source, Text, Stage string
		Number              int
		Valid, BaseValid    bool
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, tc := range rows {
		t.Run(fmt.Sprintf("%s/%d", tc.Source, tc.Number), func(t *testing.T) {
			want := tc.Valid
			r, v := CheckEntailmentGate(tc.Text)
			if v.Passed != want {
				t.Fatalf("want valid=%v: %s / %v", want, v.Message, docRules(r))
			}
		})
	}
}
