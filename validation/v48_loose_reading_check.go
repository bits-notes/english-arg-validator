package validation

import (
	"fmt"
	"regexp"
	"strings"
)

// v48.1 loose reading self-check (design review l1 items 5, 7, 8). The printed reading is the user's contract in loose
// mode, so it must be faithful to the source text and consistent across occurrences:
//   - it never drops an operator word, never inserts a meaning-bearing one, and keeps a leading "if";
//   - the same clause text gets one reading everywhere: a warning reading for a compound line that garbles it is
//     rebuilt by substituting the (faithful) reading of a contained clause;
//   - a certified step whose readings still fail either test is refused.

// Loose-only refusal rules (v48.1). The docs/rules.md fence harness runs in legacy mode, where these cases certify,
// so they are documented in prose there and fenced in validation/v481_loose_l1_test.go.
const (
	looseSubordinateSplitRule = "loose.subordinate_split"
	looseReadingCheckRule     = "loose.reading_check"
	looseInconsistentRule     = "loose.inconsistent_reading"
)

var looseOperatorWords =[]string{"if", "then", "only", "unless", "not", "no", "never", "and", "or", "every", "some",
	"each", "all", "either", "neither", "nor", "whether", "because"}

// Meaning-bearing operators the renderer never introduces; any extra occurrence is an insertion. v48.3: "not" too:
// a negative-adjunct reading "it is not the case that (X has no percept …)" reversed the premise (corpus maps-cd0ec0c242);
// a scope reading of a negated source keeps its own "not" count.
var looseNoInsertWords = wordSet("only unless never no neither nor whether because not")

var looseSpaces = regexp.MustCompile(`\s+`)

func looseNormalize(s string) string {
	s = strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(s, "(", " "), ")", " "), "\"", " "))
	return strings.Trim(looseSpaces.ReplaceAllString(s, " "), " .")
}

func looseWordCounts(s string) map[string]int {
	m := map[string]int{}
	for _, w := range v4798Words.FindAllString(strings.ToLower(s), -1) {
		m[w]++
	}
	return m
}

// looseReadingFaithful: the reading keeps every operator word of the source (at least as many times), inserts no
// meaning-bearing operator, and keeps a leading conditional "if" in front.
func looseReadingFaithful(source, reading string) bool {
	src, rd := looseWordCounts(source), looseWordCounts(reading)
	for _, op := range looseOperatorWords {
		if rd[op] < src[op] || looseNoInsertWords[op] && rd[op] > src[op] {
			return false
		}
	}
	if strings.HasPrefix(looseNormalize(source), "if ") && !strings.HasPrefix(looseNormalize(reading), "if ") {
		return false
	}
	return !looseReadingMalformed(source, reading)
}

var looseStrandedAdverb = regexp.MustCompile(`\b(?:every|each|all|some|no)\s+\S+\s+(?:\S+ly|never|always|seldom|often|sometimes|ever)\s+is such that\b`)

// looseWholeGroup: s's first "(" closes at its last character.
func looseWholeGroup(s string) bool {
	depth := 0
	for i, r := range s {
		if r == '(' {
			depth++
		} else if r == ')' {
			depth--
			if depth == 0 {
				return i == len(s)-1
			}
		}
	}
	return false
}

// looseReadingMalformed (v48.3, design review l3 item 4: structural round-trip of the printed reading). The reading must be
// a well-formed bracketing of the source: balanced parentheses; no group that closes on a dangling operator word
// ("(Alice is happy only)", l3 codexA/039); and, for a conditional source line, its "then" at the top level, never
// inside a group that crosses the if…then boundary ("If A and (B or C, then D)", l3 codexA/018, codexB/017).
func looseReadingMalformed(source, reading string) bool {
	depth := 0
	for _, r := range reading {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return true
			}
		}
	}
	if depth != 0 {
		return true
	}
	lower := strings.ToLower(reading)
	// v48.4 (design review l4 claude/104): an adverb stranded between a binder and "is such that" ("Every student rarely
	// is such that …") is not a well-formed binder.
	if looseStrandedAdverb.MatchString(lower) {
		return true
	}
	for _, op := range []string{"only", "not", "if", "then", "and", "or", "unless", "both", "either", "neither", "nor"} {
		if strings.Contains(lower, " "+op+")") {
			return true
		}
	}
	if strings.HasPrefix(looseNormalize(source), "if ") && strings.Contains(" "+strings.ToLower(source)+" ", " then ") {
		// One pair of parentheses around the whole reading ("(If he sleeps, then Bob dances)") is not a crossing group.
		for strings.HasPrefix(lower, "(") && strings.HasSuffix(lower, ")") && looseWholeGroup(lower) {
			lower = lower[1 : len(lower)-1]
		}
		depth = 0
		top := false
		for i := 0; i < len(lower); i++ {
			switch lower[i] {
			case '(':
				depth++
			case ')':
				depth--
			}
			if depth == 0 && strings.HasPrefix(lower[i:], " then ") || depth == 0 && strings.HasPrefix(lower[i:], ", then") {
				top = true
			}
		}
		if !top {
			return true
		}
	}
	return false
}

// looseLineReading returns the part of a warning reading that the renderer prints as the line's reading (the same
// filter populateStepReadings applies), without a leading "label: " gloss. Readings that are not line readings
// (conditional-family glosses, certificate-paraphrase fallbacks) are not checked here.
func looseLineReading(w GateWarning) (string, bool) {
	r := w.Reading
	if r == "" || w.Line == 0 || strings.HasPrefix(w.Rule, "cond.") || strings.Contains(r, "SEMI-FORMAL") ||
		strings.ContainsAny(r, "{}∀∃∧∨¬→↔⇒⊢⊥□◇") || strings.Contains(r, "therefore [") {
		return "", false
	}
	if i := strings.Index(r, ": "); i > 0 && !strings.ContainsAny(r[:i], "()") {
		r = r[i+2:]
	}
	return r, true
}

// looseStepLineReading: the reading populateStepReadings prints for line in step (the first warning of that step
// and line that passes its filter), without a leading "label: " gloss; "" when the source line is printed.
func looseStepLineReading(warnings []GateWarning, step, line int) string {
	for _, w := range warnings {
		if w.Step == step && w.Line == line && !strings.HasPrefix(w.Rule, "cond.") && w.Reading != "" && !strings.Contains(w.Reading, "SEMI-FORMAL") && !strings.ContainsAny(w.Reading, "{}∀∃∧∨¬→↔⇒⊢⊥□◇") {
			r := w.Reading
			if i := strings.Index(r, ": "); i > 0 && !strings.ContainsAny(r[:i], "()") {
				r = r[i+2:]
			}
			return r
		}
	}
	return ""
}

// looseCheckReadings repairs or refuses unfaithful/inconsistent loose readings. It runs after the certificate is
// final; it can only refuse, never certify.
func looseCheckReadings(report *EntailmentGateReport, result *Result, argument NumberedArgument, byNumber map[int]NumberedArgumentStep) {
	src := func(line int) string { return strings.TrimSpace(byNumber[line].Statement) }
	readingFor := map[int]string{}
	bad := map[int]bool{}
	for _, w := range report.Warnings {
		if r, ok := looseLineReading(w); ok && looseReadingFaithful(src(w.Line), r) {
			readingFor[w.Line] = r
		}
	}
	for i := range report.Warnings {
		w := &report.Warnings[i]
		if r, ok := looseLineReading(*w); !ok || looseReadingFaithful(src(w.Line), r) {
			continue
		}
		// Rebuild from a contained clause's faithful reading ("If <line 1>, then …").
		fixed := ""
		lower := strings.ToLower(src(w.Line))
		for other, r := range readingFor {
			clause := strings.ToLower(strings.TrimSuffix(src(other), "."))
			if other == w.Line || clause == "" {
				continue
			}
			if k := strings.Index(lower, clause); k >= 0 {
				candidate := src(w.Line)[:k] + "(" + r + ")" + src(w.Line)[k+len(clause):]
				if looseReadingFaithful(src(w.Line), candidate) {
					fixed = strings.TrimSuffix(candidate, ".")
					break
				}
			}
		}
		if fixed == "" {
			bad[w.Line] = true
			continue
		}
		w.Reading = fixed
		w.Alternative = ""
		readingFor[w.Line] = fixed
	}
	populateStepReadings(report, argument, report.Warnings)
	changed := false
	for i := range report.Steps {
		s := &report.Steps[i]
		if !s.Passed {
			continue
		}
		lines := append(append([]int{}, s.Citations...), s.Step)
		for _, span := range s.Ranges {
			for id := span[0]; id <= span[1]; id++ {
				lines = append(lines, id)
			}
		}
		rule, why := "", ""
		for _, a := range lines {
			if bad[a] {
				rule, why = looseReadingCheckRule, "the printed reading of this line could not be made faithful to its operator words"
			}
		}
		// One reading per repeated clause: when line a's text occurs inside line b, a's printed reading must occur
		// inside b's printed reading. design review (11/24): compare the readings this step actually prints (the first
		// matching warning, as populateStepReadings selects), not the last warning recorded for the line.
		for _, a := range lines {
			for _, b := range lines {
				ra, rb := looseStepLineReading(report.Warnings, s.Step, a), looseStepLineReading(report.Warnings, s.Step, b)
				if a == b || ra == "" && rb == "" || !strings.Contains(looseNormalize(src(b)), looseNormalize(src(a))) {
					continue
				}
				if ra == "" {
					ra = src(a)
				}
				if rb == "" {
					rb = src(b)
				}
				if !strings.Contains(looseNormalize(rb), looseNormalize(ra)) {
					rule, why = looseInconsistentRule, "the same clause would be read two different ways in this step"
				}
			}
		}
		if rule == "" {
			continue
		}
		s.Passed = false
		s.NearestForm = s.Form
		s.Mismatch = why
		s.Refusal = &StepRefusal{Rule: rule, RuleSource: "loose", Why: why,
			Hint: "Group the clause explicitly with parentheses so it has one reading, or use the strict default.",
			Span: wholeRefusalSpan(byNumber[s.Step])}
		changed = true
	}
	if changed {
		report.Passed = false
		result.Passed = false
		for _, s := range report.Steps {
			if !s.Passed {
				result.Message = fmt.Sprintf("step %d failed entailment_gate: %s", s.Step, s.Mismatch)
				break
			}
		}
	}
}
