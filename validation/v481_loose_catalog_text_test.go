package validation

import (
	"sort"
	"strings"
	"testing"
)

// design review (11/24, v48.1 install gate): every loose warning renders the user's own clause. No warning reading,
// alternative or hint may contain a catalog example, also-refuses or rewrite sentence ("Every dog is friendly").
func TestV481LooseWarningsNeverPrintCatalogSentences(t *testing.T) {
	if len(looseCatalogSentences) < len(ambFamilies) {
		t.Fatalf("catalog sentence list too short: %d", len(looseCatalogSentences))
	}
	rules := map[string]bool{}
	for _, f := range ambFamilies {
		rules["amb."+f.ID] = true
	}
	for id := range looseWarningFamilies {
		rules[id] = true
	}
	for id := range looseReadingRenderers {
		rules[id] = true
	}
	for _, n := range strictNotes {
		if strings.HasPrefix(n.ID, "scope.") || strings.HasPrefix(n.ID, "cond.") {
			rules[n.ID] = true
		}
	}
	ids := make([]string, 0, len(rules))
	for id := range rules {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	statement := "Some robot from Mars hums and Zed sings quietly."
	for _, id := range ids {
		hint := "State the reading."
		for _, f := range ambFamilies {
			if "amb."+f.ID == id {
				hint = strings.Join(f.Rewrites, " / ")
			}
		}
		warnings := []GateWarning{{Step: 1, Line: 1, Rule: id, Hint: hint}}
		steps := map[int]NumberedArgumentStep{1: {Number: 1, Statement: statement}}
		populateLooseReadings(warnings, steps, nil)
		w := warnings[0]
		for field, text := range map[string]string{"reading": w.Reading, "alternative": w.Alternative, "hint": w.Hint} {
			if looseHasCatalogSentence(text) {
				t.Errorf("%s: %s prints a catalog sentence: %q", id, field, text)
			}
		}
		if !strings.Contains(w.Reading+w.Alternative, "Zed") && !strings.Contains(w.Reading+w.Alternative, "robot") {
			t.Errorf("%s: warning does not render the clause: %q / %q", id, w.Reading, w.Alternative)
		}
	}
}

// design review (11/24, v48.1 install gate): a printed reading never repeats the step's certificate paraphrase per line.
// The certificate paraphrase spans the whole step ("Premise: … So: …"); a line's reading is that line's own clause.
func TestV481LooseReadingNeverRepeatsCertificateParaphrase(t *testing.T) {
	for _, text := range []string{
		"1. A cat is black.\n2. A cat is white.\n3. Therefore, a cat is black and a cat is white. [1,2]",
		"1. A dog is red.\n2. A dog is round.\n3. Therefore, A dog is red and A dog is round. [1,2]",
		"1. A crowd is red.\n2. A crowd is round.\n3. Therefore, A crowd is red and A crowd is round. [1,2]",
	} {
		report, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"})
		if !v.Passed {
			t.Errorf("%q: sound identical-clause step should stay valid: %s", text, v.Message)
		}
		var readings []string
		for _, w := range report.Warnings {
			readings = append(readings, w.Reading)
		}
		for _, s := range report.Steps {
			readings = append(readings, s.Reading)
			for _, r := range readings {
				if s.Paraphrase != "" && strings.Contains(r, s.Paraphrase) {
					t.Errorf("%q: reading repeats the certificate paraphrase: %q", text, r)
				}
			}
		}
		for _, r := range readings {
			for _, marker := range []string{"Premise: ", "So: ", "Bindings: "} {
				if strings.Contains(r, marker) {
					t.Errorf("%q: reading carries certificate paraphrase text %q: %q", text, marker, r)
				}
			}
		}
	}
}

// The consistency check compares the readings the step prints (first matching warning per line), not the last
// warning recorded for a line: here line 2 prints the distributive "each of them" reading while line 1's antecedent
// prints the clause verbatim, so the step stays refused.
func TestV481LooseConsistencyChecksPrintedReading(t *testing.T) {
	for _, text := range []string{
		"1. If a lot of people is in the room, then someone who is a lot of people is in the room.\n2. A lot of people is in the room.\n3. Therefore, someone who is a lot of people is in the room. [1,2]",
		// Line 3 prints "each of them is such that …" while line 1's consequent prints the clause verbatim.
		"1. If a lot of people arrived, then a lot of people is someone who arrived.\n2. A lot of people arrived.\n3. Therefore, a lot of people is someone who arrived. [1,2]",
	} {
		report, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"})
		if !v.Passed {
			if !strings.Contains(v.Message, "read two different ways") {
				t.Errorf("want loose.inconsistent_reading, got %s", v.Message)
			}
			continue
		}
		// v48.3: certified only when the consequent of line 1 and the conclusion print the same reading.
		for _, s := range report.Steps {
			parts := strings.Split(s.Reading, "; ")
			concl := strings.TrimPrefix(parts[len(parts)-1], "so ")
			if !strings.Contains(strings.ToLower(parts[0]), strings.ToLower(concl)) {
				t.Errorf("inconsistent printed readings certified: %q", s.Reading)
			}
		}
	}
}

// End to end: the probes that printed "Every dog is friendly" for a cat argument.
func TestV481LooseIndefiniteGenericRendersClause(t *testing.T) {
	for _, text := range []string{
		"1. A cat is red.\n2. A cat is round.\n3. Therefore, A cat is red and A cat is round. [1,2]",
		"1. A robot hums.\n2. Therefore, A robot hums or Zed sings. [1]",
	} {
		report, _ := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"})
		var all []string
		for _, w := range report.Warnings {
			all = append(all, w.Reading, w.Alternative, w.Hint)
		}
		for _, s := range report.Steps {
			all = append(all, s.Reading)
		}
		for _, s := range all {
			if looseHasCatalogSentence(s) || strings.Contains(strings.ToLower(s), "dog") {
				t.Errorf("%q: catalog text in warning output: %q", text, s)
			}
		}
	}
}
