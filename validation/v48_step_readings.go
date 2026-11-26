package validation

import (
	"encoding/json"
	"strings"
)

// Presentation only. The certificate remains the authority on grouping; no
// renderer's output is ever passed back into a matcher or policy guard.
func populateStepReadings(report *EntailmentGateReport, arg NumberedArgument, warnings []GateWarning) {
	lines := map[int]NumberedArgumentStep{}
	for _, s := range arg.Steps {
		lines[s.Number] = s
	}
	for i := range report.Steps {
		c := &report.Steps[i]
		if !c.Passed {
			continue
		}
		render := func(id int) string {
			s := lines[id].Statement
			if (c.Form == "notation equivalence" || c.Form == "FOL reiteration") && len(c.Citations) == 1 && len(folLiteralSpans(s)) > 0 {
				// Equivalence certifies that both lines express the same reading.
				// Prefer the user's English side to an artificial predicate gloss.
				for _, other := range append(append([]int{}, c.Citations...), c.Step) {
					if text := lines[other].Statement; text != "" && len(folLiteralSpans(text)) == 0 {
						s = text
						break
					}
				}
			}
			for _, w := range warnings {
				// Some conditional warnings describe only a subclause. Do not
				// replace an entire conditional with that subclause.
				if w.Step == c.Step && w.Line == id && !strings.HasPrefix(w.Rule, "cond.") && w.Reading != "" && !strings.Contains(w.Reading, "SEMI-FORMAL") && !strings.ContainsAny(w.Reading, "{}∀∃∧∨¬→↔⇒⊢⊥□◇") {
					return w.Reading
				}
			}
			if stepReadingFamily(c.Form) != "" || len(folLiteralSpans(s)) > 0 {
				return stepReadingClause(s, c.Paraphrase)
			}
			return s
		}
		var premises []string
		seen := map[int]bool{}
		add := func(id int) {
			if !seen[id] {
				premises = append(premises, render(id))
				seen[id] = true
			}
		}
		for _, id := range c.Citations {
			add(id)
		}
		for _, span := range c.Ranges {
			if stepReadingFamily(c.Form) != "" {
				var body []string
				for id := span[0]; id <= span[1]; id++ {
					body = append(body, render(id))
				}
				if len(body) > 1 {
					premises = append(premises, "assuming ("+strings.Join(body[:len(body)-1], "; ")+"; so "+body[len(body)-1]+")")
				} else if len(body) == 1 {
					premises = append(premises, "assuming ("+body[0]+")")
				}
				continue
			}
			for id := span[0]; id <= span[1]; id++ {
				add(id)
			}
		}
		c.Reading = strings.Join(premises, "; ")
		if c.Reading != "" {
			c.Reading += "; so "
		} else {
			c.Reading = "so "
		}
		c.Reading += render(c.Step)
	}
}

// Forms without a structural renderer deliberately retain source lines. Keep
// this classification testable so the fallback inventory cannot drift silently.
func stepReadingFamily(form string) string {
	switch {
	case strings.HasPrefix(form, "FOL "), form == "notation equivalence":
		return "notation"
	case strings.Contains(form, "universal"), strings.Contains(form, "existential"), form == "quantifier negation", form == "conversion":
		return "quantified"
	case strings.Contains(form, "conditional"), strings.Contains(form, "modus"), strings.Contains(form, "dilemma"), form == "contraposition", form == "exportation", form == "importation", form == "material implication":
		return "conditional"
	case strings.Contains(form, "conjunction"), strings.Contains(form, "disjunction"), strings.Contains(form, "disjunctive"), strings.Contains(form, "negation"), form == "De Morgan", form == "commutation", form == "distribution", form == "absorption", form == "proof by cases":
		return "grouping"
	}
	return ""
}

func stepReadingClause(source, evidence string) string {
	s := looseClean(source)
	if inner := folStrip(s); inner != s {
		return "(" + stepReadingClause(inner, evidence) + ")"
	}
	lower := strings.ToLower(folSyntax(s))
	if a, b, ok := looseCut(s, " is such that "); ok && (strings.HasPrefix(lower, "every ") || strings.HasPrefix(lower, "some ") || strings.HasPrefix(lower, "no ")) {
		return a + " is such that (" + stepReadingClause(b, evidence) + ")"
	}
	if strings.HasPrefix(lower, "if ") {
		for _, sep := range []string{", then ", " then "} {
			if a, b, ok := folSplit(s[3:], sep); ok {
				return "if (" + stepReadingClause(a, evidence) + "), then (" + stepReadingClause(b, evidence) + ")"
			}
		}
	}
	if a, b, ok := folSplit(s, " if and only if "); ok {
		return "(" + stepReadingClause(a, evidence) + ") if and only if (" + stepReadingClause(b, evidence) + ")"
	}
	// v48.3 (design review l3 codexA/039): "A only if B" keeps "only if" whole; splitting at " if " left "(A only)".
	if a, b, ok := folSplit(s, " only if "); ok {
		return "(" + stepReadingClause(a, evidence) + ") only if (" + stepReadingClause(b, evidence) + ")"
	}
	if a, b, ok := folSplit(s, " if "); ok {
		return "if (" + stepReadingClause(b, evidence) + "), then (" + stepReadingClause(a, evidence) + ")"
	}
	if strings.HasPrefix(lower, "it is not the case that ") {
		return "it is not the case that (" + stepReadingClause(s[len("it is not the case that "):], evidence) + ")"
	}
	if strings.Contains(lower, " and ") && strings.Contains(lower, " or ") {
		a, b := looseGroupingReading(s)
		if looseGroupingEvidence(b, evidence) && !looseGroupingEvidence(a, evidence) {
			return b
		}
		if looseGroupingEvidence(a, evidence) {
			return a
		}
		// Without a witness, do not manufacture precedence.
		return s
	}
	if strings.HasPrefix(lower, "every ") || strings.HasPrefix(lower, "each ") || strings.HasPrefix(lower, "some ") {
		if strings.Contains(lower, " is such that ") {
			return s
		}
		// A quantified clause can itself be one operand of a coordination.
		// In that case the certificate's grouping takes priority.
		if !strings.Contains(lower, " and ") && !strings.Contains(lower, " or ") {
			subject, pred := looseSubject(s)
			if pred != "" {
				return subject + " is such that that " + looseScaffoldNoun(subject) + " " + pred
			}
		}
	}
	for _, p := range []struct{ sep, prefix string }{{" and ", "both "}, {" or ", "either "}} {
		t := s
		if strings.HasPrefix(strings.ToLower(t), p.prefix) {
			t = t[len(p.prefix):]
		}
		if a, b, ok := folSplit(t, p.sep); ok {
			return p.prefix + "(" + stepReadingClause(a, evidence) + ")" + p.sep + "(" + stepReadingClause(b, evidence) + ")"
		}
	}
	// Explicit atom literals are already user-supplied notation. Spell their
	// delimiters in words instead of leaking braces into the English reading.
	if len(folLiteralSpans(s)) > 0 {
		return stepReadingLiterals(s)
	}
	return s
}

// Decode only notation delimiters; keep symbol and name payloads verbatim.
func stepReadingLiterals(s string) string {
	spans := folLiteralSpans(s)
	for i := len(spans) - 1; i >= 0; i-- {
		span := spans[i]
		literal := s[span[0]:span[1]]
		raw := literal[5 : len(literal)-1]
		var parts []string
		start, quoted, escaped := 0, false, false
		add := func(end int) {
			value := strings.TrimSpace(raw[start:end])
			var decoded string
			if json.Unmarshal([]byte(value), &decoded) == nil {
				value = decoded
			}
			parts = append(parts, value)
		}
		for j, r := range raw {
			if escaped {
				escaped = false
				continue
			}
			if quoted && r == '\\' {
				escaped = true
				continue
			}
			if r == '"' {
				quoted = !quoted
			}
			if r == ',' && !quoted {
				add(j)
				start = j + 1
			}
		}
		add(len(raw))
		text := parts[0]
		if strings.HasPrefix(strings.ToLower(literal), "atom{") {
			switch {
			case len(parts) == 2 && strings.HasPrefix(parts[0], "is/"):
				text = parts[1] + " is " + strings.TrimPrefix(parts[0], "is/")
			case len(parts) == 3 && !strings.Contains(parts[0], "/"):
				text = parts[1] + " " + parts[0] + " " + parts[2]
			case len(parts) > 1:
				text = "the predicate (" + parts[0] + ") holds of (" + strings.Join(parts[1:], ", ") + ")"
			}
		}
		s = s[:span[0]] + text + s[span[1]:]
	}
	return s
}
