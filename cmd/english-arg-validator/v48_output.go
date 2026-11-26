package main

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/bits-notes/english-arg-validator/validation"
)

func verdictStatus(v verdict) string {
	if v.Valid && v.Mode == "loose" && len(v.Warnings) > 0 {
		return fmt.Sprintf("VALID (loose; %d warnings)", len(v.Warnings))
	}
	return verdictWord(v.Valid)
}

func printLooseReadings(w io.Writer, v verdict) {
	if v.Mode != "loose" {
		return
	}
	if v.Entailment != nil {
		raw, _ := json.Marshal(v.Entailment.Details["steps"])
		var steps []validation.EntailmentGateStepReport
		if json.Unmarshal(raw, &steps) == nil {
			for _, s := range steps {
				if s.Passed {
					fmt.Fprintf(w, "step %d reading: %s\n", s.Step, s.Reading)
				}
			}
		}
	}
	for _, warning := range v.Warnings {
		fmt.Fprintf(w, "warning step %d [%s]: certified on: %s; not certified: %s\n", warning.Step, warning.Rule, warning.Reading, warning.Alternative)
	}
}

// Once certificates exist, the syntax diagnostic's warning copies must use
// the same attribution as the top-level report. Syntax-only failures retain
// their source diagnostics because no certificate exists yet.
func attributeSyntaxWarnings(v *verdict) {
	old, ok := v.Syntax.Details["warnings"].([]validation.GateWarning)
	if !ok || len(old) == 0 {
		return
	}
	rules := map[string]bool{}
	for _, w := range old {
		rules[w.Rule] = true
	}
	var attributed []validation.GateWarning
	for _, w := range v.Warnings {
		for _, rule := range w.Rules {
			if rules[rule] {
				attributed = append(attributed, w)
				break
			}
		}
	}
	if len(attributed) > 0 {
		v.Syntax.Details["warnings"] = attributed
	}
}
