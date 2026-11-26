package validation

import (
	"fmt"
	"regexp"
	"strings"
)

// Only a leading every/each/all noun phrase selects the convention. Never
// search past an earlier binder or project existential/counting determiners
// before making this decision. Scope traversal handles explicit outer frames.
func everyFirst(s string) bool {
	words := strings.Fields(strings.ToLower(strings.TrimSpace(s)))
	if len(words) < 3 {
		return false
	}
	switch words[0] {
	case "every", "each":
		return true
	case "all":
		return words[1] != "the" || len(words) >= 4
	}
	return false
}

// Closed advisory vocabulary, not an inference rule. Plain repeated universals
// and predicate nominals ("is a friend") do not need a scope advisory.
var everyScopeMarker = regexp.MustCompile(`\b(?:some|any|no|exactly|at least|at most|more than|fewer than|most|few|several|many|half|quarter|majority|minority|percent|percentage|hardly|nearly|almost|same|different|likely|unlikely|certain|sure|bound|liable|expected|guaranteed|supposed|seems?|appears?)\b|\b(?:` + countingNumeral + `)\b`)

func everyScopeNote(statement string) (StrictNote, bool) {
	s := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(statement), "."))
	if !everyFirst(s) || strings.Contains(s, " is such that ") {
		return StrictNote{}, false
	}
	words := strings.Fields(s)
	start := 1
	if words[0] == "all" && words[1] == "the" {
		start = 2
	}
	end := start + 1
	// Copular classes can have modifiers; the non-copular register has a
	// single-word class and opaque predicate.
	for i := start + 1; i < len(words); i++ {
		if words[i] == "is" || words[i] == "are" {
			end = i
			break
		}
		if ambFinite[words[i]] {
			break
		}
	}
	class, predicate := strings.Join(words[start:end], " "), strings.Join(words[end:], " ")
	if !everyScopeMarker.MatchString(predicate) {
		return StrictNote{}, false
	}
	if words[0] == "all" {
		// Avoid inventing singular noun/verb spellings in the verbatim plural
		// register. The schematic rewrite is the same convention.
		class, predicate = "N", "…"
	}
	return StrictNote{ID: "note.every_wide_scope", Name: "Every-first scope", Since: "v47.5", Why: fmt.Sprintf("Read as: for each %s, that %s %s. For clarity, write %q or %q.", class, class, predicate, "Each "+class+" "+predicate, "Every "+class+" is such that that "+class+" "+predicate)}, true
}

func attachEveryScopeNotes(arg NumberedArgument, report *EntailmentGateReport) {
	if !report.Passed {
		return
	}
	expanded, _, err := ExpandNumberedArgumentBridges(arg)
	if err != nil {
		return
	}
	steps := map[int]NumberedArgumentStep{}
	for _, step := range expanded.Steps {
		steps[step.Number] = step
	}
	for i := range report.Steps {
		step := &report.Steps[i]
		if !step.Passed {
			continue
		}
		seen := map[string]bool{}
		for _, id := range step.Citations {
			for _, note := range everyScopeNotes(steps[id].Statement, 0) {
				if !seen[note.Why] {
					step.Notes = append(step.Notes, note)
					seen[note.Why] = true
				}
			}
		}
	}
}

// Scope-sensitive clauses can also be reused inside an explicit Boolean,
// conditional or negation frame. Follow the same closed scope boundaries as
// the ambiguity guard; do not infer a scope boundary inside opaque prose.
func everyScopeNotes(statement string, depth int) []StrictNote {
	if depth > 32 || strings.Contains(strings.ToLower(statement), " is such that ") {
		return nil
	}
	s := folStrip(strings.TrimSpace(statement))
	if units := ambUnits(s, 0); len(units) > 1 {
		var out []StrictNote
		for _, unit := range units {
			out = append(out, everyScopeNotes(unit, depth+1)...)
		}
		return out
	}
	if op, a, b, managed, why := gateGroupingPlan(s); managed && why == "" && op != "" && a != "" && b != "" {
		return append(everyScopeNotes(a, depth+1), everyScopeNotes(b, depth+1)...)
	}
	if ambStripPrefix.MatchString(s) {
		return everyScopeNotes(ambStripPrefix.ReplaceAllString(s, ""), depth+1)
	}
	if note, ok := everyScopeNote(s); ok {
		return []StrictNote{note}
	}
	return nil
}
