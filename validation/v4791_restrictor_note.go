package validation

import "strings"

const v479BracketedRestrictorNoteText = `Read as: everything inside the brackets, indefinites included, takes scope inside the relative clause ("every situation in which (Alice sees a child)" = every situation in which Alice sees some child or other).`

// This is the existing 5d escape, shared by the verdict and advisory paths.
// Preserve the raw group boundary: words alone cannot distinguish two groups
// or material between the closing bracket and the main verb.
func (p strictRules) v479RestrictorGroup(raw string) (string, bool) {
	if !strings.HasPrefix(raw, "(") {
		return "", false
	}
	depth := 0
	for at, r := range raw {
		if r == '(' {
			depth++
		}
		if r == ')' {
			depth--
			if depth == 0 {
				tail := strings.TrimSpace(raw[at+1:])
				words := v477Words.FindAllString(tail, -1)
				if len(words) > 0 && !strings.HasPrefix(tail, "(") && p.v479Verb(words[0], 0) {
					return raw[1:at], true
				}
				return "", false
			}
		}
	}
	return "", false
}

func (p strictRules) v479BracketedRestrictorNote(s string) (StrictNote, bool) {
	s = normalizeClause(s)
	loc := v477Words.FindAllStringIndex(s, -1)
	w, end, _ := p.v477Subject(s)
	if end == 0 {
		return StrictNote{}, false
	}
	for i := end; i < len(w); i++ {
		marker := w[i]
		if marker != "who" && marker != "that" && marker != "which" && marker != "whom" {
			if p.v479Verb(marker, 0) {
				return StrictNote{}, false
			}
			continue
		}
		body, ok := p.v479RestrictorGroup(strings.TrimSpace(s[loc[i][1]:]))
		if ok && p.v479RelativeBodyIndefinite(v477Words.FindAllString(body, -1)) {
			return StrictNote{ID: "note.bracketed_restrictor_scope", Name: "Bracketed restrictor scope", Since: "v47.9.1", Why: v479BracketedRestrictorNoteText}, true
		}
		return StrictNote{}, false
	}
	return StrictNote{}, false
}

func attachBracketedRestrictorNotes(arg NumberedArgument, report *EntailmentGateReport) {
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
	p := allStrictRules()
	p.slotNames = schematicNameEvidence(steps)
	for i := range report.Steps {
		step := &report.Steps[i]
		if !step.Passed {
			continue
		}
		ids := append([]int{step.Step}, step.Citations...)
		for _, id := range ids {
			source := steps[id]
			p.vocabulary = source.vocabulary
			if note, ok := p.v479BracketedRestrictorNote(source.Statement); ok {
				step.Notes = append(step.Notes, note)
				break
			}
		}
	}
}
