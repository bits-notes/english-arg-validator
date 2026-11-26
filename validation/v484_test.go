package validation

import (
	"strings"
	"testing"
)

// v48.4 (s4 codexB/023, 056): seals hold no reflexive bound outside them, "oneself"/"self" included.
func TestV484SealReflexives(t *testing.T) {
	for _, r := range []string{"oneself", "self", "himself", "themselves", "myself"} {
		text := "Names: Alice\n1. Every student [likes " + r + "].\n2. Alice is a student.\n3. Therefore, Alice [likes " + r + "]. [1,2]"
		if ok, _ := v483Valid(text, "strict"); ok {
			t.Errorf("strict certifies a seal with an outside-bound reflexive %q", r)
		}
	}
}

// v48.4 (design review s4: claude/064, 070, 098; codexB/057, 078): frequency words are not scaffold tails in strict; pure
// manner words stay valid, and a frequency word on a named subject stays valid.
func TestV484FrequencyScaffoldTails(t *testing.T) {
	for _, text := range []string{
		"1. Every student is such that that student reads weekly.\n2. Every teacher is a student.\n3. Therefore, every teacher is such that that teacher reads weekly. [1,2]",
		"1. No student is such that that student sleeps daily.\n2. Every teacher is a student.\n3. Therefore, no teacher is such that that teacher sleeps daily. [1,2]",
		"Names: Alice\n1. Every student is such that that student reads weekly.\n2. Alice is a student.\n3. Therefore, Alice reads weekly. [1,2]",
	} {
		if ok, _ := v483Valid(text, "strict"); ok {
			t.Errorf("strict certifies a frequency scaffold tail: %q", text)
		}
	}
	for _, text := range []string{
		"Names: Alice\n1. Every student is such that that student reads quickly.\n2. Alice is a student.\n3. Therefore, Alice reads quickly. [1,2]",
		"Names: Alice\n1. Alice reads daily.\n2. Therefore, Alice reads daily. [1]",
	} {
		if ok, msg := v483Valid(text, "strict"); !ok {
			t.Errorf("control should stay valid: %q: %s", text, msg)
		}
	}
}

// v48.4 (design review s4 codexA/062, 063): an object followed by a PP is not extracted for identity or EG in strict.
func TestV484ObjectBeforePP(t *testing.T) {
	for _, text := range []string{
		"Names: Carol\n1. Alice greets the teacher in the garden.\n2. The teacher is identical to Carol.\n3. Therefore, Alice greets Carol in the garden. [1,2]",
		"1. Alice greets the teacher in the garden.\n2. The teacher is a doctor.\n3. Therefore, some doctor is such that Alice greets that doctor in the garden. [1,2]",
	} {
		if ok, _ := v483Valid(text, "strict"); ok {
			t.Errorf("strict extracts an object before a PP: %q", text)
		}
	}
	control := "Names: Carol\n1. Alice greets the teacher.\n2. The teacher is identical to Carol.\n3. Therefore, Alice greets Carol. [1,2]"
	if ok, msg := v483Valid(control, "strict"); !ok {
		t.Errorf("control should stay valid: %s", msg)
	}
	verbatim := "1. Alice greets the teacher in the garden.\n2. Therefore, Alice greets the teacher in the garden. [1]"
	if ok, msg := v483Valid(verbatim, "strict"); !ok {
		t.Errorf("verbatim reuse should stay valid: %s", msg)
	}
}

// v48.4 (design review l4 claude/104, 012): a quantified subject followed by a frequency/negative adverb binds its own noun;
// the adverb stays inside the scaffold body, and a stranded adverb before "is such that" is a malformed reading.
func TestV484QuantifiedAdverbReading(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{"1. Every student rarely sleeps.\n2. Alice is a student.\n3. Therefore, Alice rarely sleeps. [1,2]", "Every student is such that that student rarely sleeps"},
		{"1. Every student never sleeps.\n2. Alice is a student.\n3. Therefore, Alice never sleeps. [1,2]", "Every student is such that that student never sleeps"},
	} {
		report, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: "loose"})
		if !v.Passed {
			t.Errorf("%q: should stay valid: %s", tc.text, v.Message)
			continue
		}
		found := false
		for _, s := range report.Steps {
			if strings.Contains(s.Reading, tc.want) {
				found = true
			}
			if strings.Contains(s.Reading, "rarely is such that") || strings.Contains(s.Reading, "never is such that") {
				t.Errorf("stranded adverb in reading: %q", s.Reading)
			}
		}
		if !found {
			t.Errorf("%q: want reading %q in %+v", tc.text, tc.want, report.Steps)
		}
	}
	if !looseReadingMalformed("Every student rarely sleeps", "Every student rarely is such that that individual sleeps") {
		t.Error("stranded adverb before is such that should be malformed")
	}
	if looseReadingMalformed("Every student rarely sleeps", "Every student is such that that student rarely sleeps") {
		t.Error("well-formed scaffold reading flagged")
	}
}

// v48.4 (design review ruling, writer multiple-independent-01): a counterfactual 'would' inside a seal under an unsealed
// 'if' is still a counterfactual; strict refuses detaching from it (pb: counterfactual-to-material stays refused).
// Verbatim transport into and out of a conjunction stays valid; an indicative sealed consequent stays valid.
func TestV484SealedCounterfactual(t *testing.T) {
	for _, text := range []string{
		"1. The city [has high evening attendance].\n2. If X [has high evening attendance], then X [would serve more patrons by closing later].\n3. Therefore, the city [would serve more patrons by closing later]. [1,2]",
		"1. The city [has high evening attendance].\n2. If X [has high evening attendance], then X [were to gain patrons by closing later].\n3. Therefore, the city [were to gain patrons by closing later]. [1,2]",
	} {
		if ok, _ := v483Valid(text, "strict"); ok {
			t.Errorf("strict detaches a sealed counterfactual: %q", text)
		}
	}
	for _, text := range []string{
		"1. The city [has high evening attendance].\n2. If X [has high evening attendance], then X [serves more patrons by closing later].\n3. Therefore, the city [serves more patrons by closing later]. [1,2]",
		"1. The city [would serve more patrons by closing later].\n2. If X [would serve more patrons by closing later], then X [should extend library hours].\n3. Therefore, the city [should extend library hours]. [1,2]",
		"1. If the city [has high evening attendance], then the city [would serve more patrons by closing later].\n2. The city [has a library].\n3. Therefore, (if the city [has high evening attendance], then the city [would serve more patrons by closing later]) and (the city [has a library]). [1,2]",
	} {
		if ok, msg := v483Valid(text, "strict"); !ok {
			t.Errorf("control should stay valid: %q: %s", text, msg)
		}
	}
}

// v48.4 (design review seal-bypass ruling): pb's strict-if rule keeps modus ponens with a non-conditional consequent only
// (McGee). A sealed consequent containing if/unless/provided/whenever is a conditional consequent; an 'if' inside a
// sealed ANTECEDENT stays valid.
func TestV484SealedNestedConsequent(t *testing.T) {
	for _, w := range []string{"if", "unless", "provided", "whenever"} {
		text := "1. The city [has high attendance].\n2. If the city [has high attendance], then the city [gains patrons " + w + " the city opens late].\n3. Therefore, the city [gains patrons " + w + " the city opens late]. [1,2]"
		if ok, _ := v483Valid(text, "strict"); ok {
			t.Errorf("strict detaches a sealed conditional consequent (%s)", w)
		}
	}
	control := "1. The city [gains patrons if the city opens late].\n2. If the city [gains patrons if the city opens late], then the city [should open late].\n3. Therefore, the city [should open late]. [1,2]"
	if ok, msg := v483Valid(control, "strict"); !ok {
		t.Errorf("control should stay valid: %s", msg)
	}
}
