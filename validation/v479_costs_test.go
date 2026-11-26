package validation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Opt-in bounded writer benchmark. No corpus sweep is run by this test.
func TestV479WriterBench(t *testing.T) {
	output := os.Getenv("V479_WRITER_OUTPUT")
	if output == "" {
		t.Skip("set V479_WRITER_OUTPUT to a JSON output path")
	}
	paths, err := filepath.Glob(filepath.Join(corporaRoot(t), "writer-bench-neon", "out", "*", "*", "final.json"))
	if err != nil || len(paths) == 0 || len(paths) > 128 {
		t.Fatalf("writer finals: %d, %v", len(paths), err)
	}
	type row struct {
		Path   string
		Passed bool
		Rules  []string
	}
	rows := []row{}
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var final struct {
			Verdict string `json:"verdict"`
		}
		if err := json.Unmarshal(b, &final); err != nil {
			t.Fatal(err)
		}
		if final.Verdict == "no_argument" {
			rows = append(rows, row{Path: path})
			continue
		}
		argument, err := os.ReadFile(filepath.Join(filepath.Dir(path), "argument.txt"))
		if err != nil {
			t.Fatal(err)
		}
		r, v := CheckEntailmentGate(string(argument))
		rows = append(rows, row{path, v.Passed, docRules(r)})
	}
	b, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(output, b, 0600); err != nil {
		t.Fatal(err)
	}
}

// Read just the expressly named private control; never embed its contents.
func TestV479PrivateControl(t *testing.T) {
	if os.Getenv("V479_PRIVATE_CONTROL") == "" {
		t.Skip("set V479_PRIVATE_CONTROL=1")
	}
	b, err := os.ReadFile(filepath.Join(corporaRoot(t), "fol-check", "ie", "wilkinson-2021__A217.txt"))
	if err != nil {
		t.Fatal(err)
	}
	report, _ := CheckEntailmentGate(string(b))
	for _, number := range []int{3, 6} {
		found := false
		for _, step := range report.Steps {
			if step.Step == number {
				found = true
				if !step.Passed || step.Form != "universal syllogism" {
					t.Errorf("step %d: passed=%v form=%s", number, step.Passed, step.Form)
				}
			}
		}
		if !found {
			t.Errorf("missing step %d", number)
		}
	}
}
