package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/bits-notes/english-arg-validator/validation"
)

func TestV48Loose3EndToEnd(t *testing.T) {
	cases := []struct {
		text, reading string
		warnings      int
	}{
		{"1. Every student sleeps.\n2. Alice is a student.\n3. Therefore, Alice sleeps. [1,2]", "Every student is such that that student sleeps; Alice is a student; so Alice sleeps", 0},
		{"1. Ann sings and Bob dances or Cal reads.\n2. Therefore, Ann sings. [1]", "Ann sings and (Bob dances or Cal reads); so Ann sings", 1},
	}
	for _, tc := range cases {
		var out, err bytes.Buffer
		if code := run([]string{"--loose", "--json"}, strings.NewReader(tc.text), &out, &err); code != exitValid {
			t.Fatal(code, out.String(), err.String())
		}
		var wire struct {
			Valid      bool                     `json:"valid"`
			Warnings   []validation.GateWarning `json:"warnings"`
			Entailment struct {
				Details struct {
					Steps []validation.EntailmentGateStepReport `json:"steps"`
				} `json:"details"`
			} `json:"entailment"`
		}
		if e := json.Unmarshal(out.Bytes(), &wire); e != nil {
			t.Fatal(e)
		}
		if !wire.Valid || len(wire.Warnings) != tc.warnings || len(wire.Entailment.Details.Steps) != 1 || wire.Entailment.Details.Steps[0].Reading != tc.reading {
			t.Fatal(out.String())
		}
		if tc.warnings != 0 {
			w := wire.Warnings[0]
			if w.Step != 2 || w.Line != 1 || strings.Join(w.Rules, ",") != "scope.mixed_andor,amb.connective-grouping" {
				t.Fatal(w)
			}
		}
		out.Reset()
		err.Reset()
		if code := run([]string{"--loose"}, strings.NewReader(tc.text), &out, &err); code != exitValid {
			t.Fatal(code, err.String())
		}
		if !strings.Contains(out.String(), " reading: "+tc.reading+"\n") || strings.Contains(out.String(), "SEMI-FORMAL") || strings.ContainsAny(out.String(), "{}∀∃∧∨⊢") {
			t.Fatal(out.String())
		}
	}
}

func TestV48Loose3SyntaxWarningCopies(t *testing.T) {
	v := checkLocal("1. Ann sings and Bob dances or Cal reads.\n2. Therefore, Ann sings. [1]", false, "loose")
	warnings := v.Syntax.Details["warnings"].([]validation.GateWarning)
	if len(warnings) != 1 || warnings[0].Step != 2 || warnings[0].Line != 1 || len(warnings[0].Rules) != 2 {
		t.Fatal(warnings)
	}
}
