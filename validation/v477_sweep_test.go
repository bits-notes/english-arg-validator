package validation

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Optional reproducible audit over the externally collected bar rounds. The
// baseline JSONL is produced by workspace/v477_sweep_test.go on 6fefee9.
func TestV477SweepCost(t *testing.T) {
	path := os.Getenv("V477_BASELINE")
	if path == "" {
		t.Skip("set V477_BASELINE to the 6fefee9 JSONL")
	}
	in, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(os.Getenv("V477_COST_OUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	enc := json.NewEncoder(out)
	scan := bufio.NewScanner(in)
	scan.Buffer(make([]byte, 65536), 8*1024*1024)
	for scan.Scan() {
		var row struct {
			Path   string
			Passed bool
			Report EntailmentGateReport
		}
		if err := json.Unmarshal(scan.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(row.Path)
		if err != nil {
			t.Fatal(err)
		}
		a, _ := ParseNumberedArgumentAllowingNoConclusions(string(b))
		stepMap := map[int]NumberedArgumentStep{}
		for _, s := range a.Steps {
			stepMap[s.Number] = s
		}
		p := allStrictRules()
		p.vocabulary = vocabularyOf(stepMap)
		p.slotNames = schematicNameEvidence(stepMap)
		flagged := map[string]string{}
		occurrences := 0
		for _, s := range a.Steps {
			for w, f := range p.v477Misspellings(s.Statement) {
				flagged[w] = f
			}
			for _, w := range v477Words.FindAllString(strings.ToLower(s.Statement), -1) {
				if flagged[w] != "" {
					occurrences++
				}
			}
		}
		item3 := false
		for _, checked := range row.Report.Steps {
			form := strings.ToLower(checked.Form)
			if strings.Contains(form, "instantiation") || strings.Contains(form, "distribution") || form == "relational scope conversion" || form == "relative clause inference" {
				for _, id := range append([]int{checked.Step}, checked.Citations...) {
					if p.v477AdverbialRefused(stepMap[id].Statement) {
						item3 = true
					}
				}
			}
		}
		r, v := CheckEntailmentGate(string(b), notesOn)
		if !row.Passed && v.Passed {
			t.Errorf("new VALID: %s", row.Path)
		}
		if err := enc.Encode(struct {
			Path                 string
			Before, After, Item3 bool
			Flags                map[string]string
			Occurrences          int
			Rules                []string
		}{row.Path, row.Passed, v.Passed, row.Passed && item3, flagged, occurrences, docRules(r)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
}
