package validation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type v48Baseline struct {
	File    string
	Index   int
	Passed  bool
	Message string
	Steps   []EntailmentGateStepReport
}

func TestV48LegacyFences(t *testing.T) {
	files, err := filepath.Glob("testdata/*fences*.json")
	if err != nil || len(files) == 0 {
		t.Fatal("missing fences", err)
	}
	var got []v48Baseline
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var cases []struct{ Text string }
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(file, err)
		}
		for i, c := range cases {
			if c.Text == "" {
				t.Fatalf("empty fence %s/%d", file, i)
			}
			report, result := CheckEntailmentGate(c.Text, EntailmentGateOptions{Mode: "legacy"})
			got = append(got, v48Baseline{file, i, result.Passed, result.Message, report.Steps})
		}
	}
	const golden = "testdata/v48_legacy_golden.json"
	raw, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	var want []v48Baseline
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	// JSON roundtrip normalizes omitted empty slices.
	encoded, _ := json.Marshal(got)
	_ = json.Unmarshal(encoded, &got)
	if len(got) != len(want) {
		t.Fatalf("fences: got %d want %d", len(got), len(want))
	}
	for i := range got {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("%s/%d changed: got %+v want %+v", got[i].File, got[i].Index, got[i], want[i])
		}
	}
}
