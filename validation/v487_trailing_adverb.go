package validation

import "strings"

// v48.7 quality (design review l7 claude/176): "Alice sleeps and Bob dances probably" (no comma) certified "Alice sleeps"
// with no warning; the shared ambiguity detector, which legacy also runs, does not see a comma-less trailing sentence
// adverb. Loose adds the amb.conjunction-modifier WARN itself, with the wide alternative in the user's words. The
// verdict stays WARN (the narrow reading, adverb on the last conjunct, is a reading of the text).
func looseWarnTrailingAdverb(report *EntailmentGateReport, byNumber map[int]NumberedArgumentStep) {
	for _, s := range report.Steps {
		if !s.Passed {
			continue
		}
		for _, id := range s.Citations {
			line := looseClean(byNumber[id].Statement)
			f := strings.Fields(line)
			if len(f) < 4 || strings.HasSuffix(f[len(f)-2], ",") {
				continue
			}
			last := strings.ToLower(strings.Trim(f[len(f)-1], ".,;"))
			lower := " " + strings.ToLower(line) + " "
			if !looseTrailingSentenceAdverbs[last] || !(strings.Contains(lower, " and ") || strings.Contains(lower, " or ")) {
				continue
			}
			if normalizeClause(byNumber[s.Step].Statement) == normalizeClause(line) {
				continue // verbatim reuse reads the line once
			}
			dup := false
			for _, w := range report.Warnings {
				if w.Step == s.Step && w.Line == id && w.Rule == "amb.conjunction-modifier" {
					dup = true
				}
			}
			if dup {
				continue
			}
			reading, alternative := looseCoordinationReading(line)
			report.Warnings = append(report.Warnings, GateWarning{Step: s.Step, Line: id, Rule: "amb.conjunction-modifier",
				Rules: []string{"amb.conjunction-modifier"},
				Why:   "A trailing sentence adverb can qualify only the last conjunct or the whole coordination.",
				Hint:  looseClauseHint(line), Reading: reading, Alternative: alternative})
		}
	}
}
