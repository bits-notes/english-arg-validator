package validation

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

type v479AuditStep struct {
	Number    int
	Passed    bool
	Form      string
	Citations []int
	Ranges    [][2]int
	Rule      string
}
type v479AuditRow struct {
	Path       string
	Passed     bool
	Steps      []v479AuditStep
	Rules      []string
	EveryFirst []int
}

// Portable to the baseline checkout; no dependency on the new rule/parser.
// This is a bounded opt-in sample, never the full sweep.
func TestV479BoundedAudit(t *testing.T) {
	input, output := os.Getenv("V479_AUDIT_PATHS"), os.Getenv("V479_AUDIT_OUTPUT")
	if input == "" || output == "" {
		t.Skip("set V479_AUDIT_PATHS and V479_AUDIT_OUTPUT")
	}
	b, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	if err = json.Unmarshal(b, &paths); err != nil {
		t.Fatal(err)
	}
	if len(paths) > 256 {
		t.Fatal("bounded audit permits at most 256 files")
	}
	rows := []v479AuditRow{}
	start := time.Now()
	for _, path := range paths {
		if time.Since(start) > 180*time.Second {
			t.Fatal("bounded audit exceeded three minutes")
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		r, v := CheckEntailmentGate(string(b))
		row := v479AuditRow{Path: path, Passed: v.Passed, Rules: docRules(r)}
		arg, syntax := ParseNumberedArgumentAllowingNoConclusions(string(b))
		if syntax.Passed {
			for _, step := range arg.Steps {
				if everyFirst(normalizeClause(step.Statement)) {
					row.EveryFirst = append(row.EveryFirst, step.Number)
				}
			}
		}
		for _, s := range r.Steps {
			rule := ""
			if s.Refusal != nil {
				rule = s.Refusal.Rule
			}
			row.Steps = append(row.Steps, v479AuditStep{s.Step, s.Passed, s.Form, s.Citations, s.Ranges, rule})
		}
		rows = append(rows, row)
	}
	for _, tc := range v478Attempts {
		r, v := CheckEntailmentGate(tc.text)
		rows = append(rows, v479AuditRow{Path: "r8/" + tc.name, Passed: v.Passed, Rules: docRules(r)})
	}
	b, err = json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(output, b, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("audited %d files and %d embedded r8 fixtures in %s", len(paths), len(v478Attempts), time.Since(start))
}
