package validation

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestV478Costs(t *testing.T) {
	if os.Getenv("V478_COSTS") == "" {
		t.Skip("external audit")
	}
	in, err := os.Open("../workspace/v478-before.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create("../workspace/v478-costs.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	enc := json.NewEncoder(out)
	scan := bufio.NewScanner(in)
	scan.Buffer(make([]byte, 65536), 8*1024*1024)
	for scan.Scan() {
		var row struct {
			Group, Path string
			Passed      bool
			Report      EntailmentGateReport
		}
		if err = json.Unmarshal(scan.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(row.Path)
		if err != nil {
			t.Fatal(err)
		}
		r, v := CheckEntailmentGate(string(b))
		if !row.Passed && v.Passed {
			t.Errorf("NEW VALID: %s", row.Path)
		}
		a, _ := ParseNumberedArgumentAllowingNoConclusions(string(b))
		steps := map[int]NumberedArgumentStep{}
		for _, s := range a.Steps {
			steps[s.Number] = s
		}
		p := allStrictRules()
		p.slotNames = schematicNameEvidence(steps)
		p.vocabulary = vocabularyOf(steps)
		heads := map[string]bool{}
		pps := map[string]string{}
		only := false
		for _, checked := range row.Report.Steps {
			form := strings.ToLower(checked.Form)
			if !strings.Contains(form, "instantiation") && !strings.Contains(form, "distribution") && form != "relational scope conversion" && form != "relative clause inference" {
				continue
			}
			for _, id := range append([]int{checked.Step}, checked.Citations...) {
				s := steps[id].Statement
				if p.v477PluralSubject(s) && !p.v478OldPluralSubject(s) {
					w, end, _ := p.v477Subject(s)
					if end > 0 {
						heads[w[end-1]] = true
					}
				}
				if p.v477AdverbialRefused(s) && !p.v478OldAdverbialRefused(s) {
					w, end, _ := p.v477Subject(s)
					for i := end; i < len(w); i++ {
						if w[i] == "only" && !(i+1 < len(w) && v477Numeral(w[i+1])) {
							only = true
						}
						if v478PPStart(w, i) && !p.v478NonAdverbialPP(w, i, end) && !p.v478PPAllowed(w, i) {
							pps[strings.Join(w[i:], " ")] = p.v478PPObjectType(w, i)
						}
					}
				}
			}
		}
		if err = enc.Encode(struct {
			Group, Path   string
			Before, After bool
			Heads         map[string]bool
			PPs           map[string]string
			Only          bool
			Rules         []string
		}{row.Group, row.Path, row.Passed, v.Passed, heads, pps, only, docRules(r)}); err != nil {
			t.Fatal(err)
		}
	}
	if err = scan.Err(); err != nil {
		t.Fatal(err)
	}
}
