package validation

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestV4795Fences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4795_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Number int
		Text   string
		Valid  bool
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, tc := range rows {
		t.Run(fmt.Sprint(tc.Number), func(t *testing.T) {
			r, v := CheckEntailmentGate(tc.Text)
			if v.Passed != tc.Valid {
				t.Fatalf("want valid=%v: %s / %v", tc.Valid, v.Message, docRules(r))
			}
		})
	}
}

func TestV4795GroupedConjunctionBoundaries(t *testing.T) {
	for _, tc := range []struct {
		tail, conclusion string
		valid            bool
	}{
		{"The gate is open", "both (the gate is open) and (the roof leaked) and (the wall cracked)", true},
		{"Most garden soil is dry", "both (the wall cracked) and (the roof leaked) and (most garden soil is dry)", false},
		{"Exactly three gates are open", "both (the wall cracked) and (the roof leaked) and (exactly three gates are open)", false},
		{"Most garden soil is dry", "the wall cracked and the roof leaked and most garden soil is dry", true},
		{"The gate is open", "both (the wall cracked) and (the roof leaked) and (the gate is closed)", false},
		{"The gate is open", "both (the wall cracked) and (the wall cracked) and (the gate is open)", false},
	} {
		_, r := CheckEntailmentGate("1. The wall cracked.\n2. The roof leaked.\n3. " + tc.tail + ".\n4. Therefore, " + tc.conclusion + ". [1,2,3]")
		if r.Passed != tc.valid {
			t.Errorf("%s: %s", tc.conclusion, r.Message)
		}
	}
}

func TestV4795FrontedPPBoundary(t *testing.T) {
	for _, tc := range []struct {
		clause string
		valid  bool
	}{
		{"Both (at every point, the wall was dry) and (the roof was sound)", true},
		{"Both at every point, the wall was dry and the roof was sound", false},
		{"Both (at every point, perhaps the wall was dry) and (the roof was sound)", false},
	} {
		_, r := CheckEntailmentGate("1. " + tc.clause + ".\n2. Therefore, the roof was sound. [1]")
		if r.Passed != tc.valid {
			t.Errorf("%s: %s", tc.clause, r.Message)
		}
	}
}

func TestV4795PrettyClearIsOpaque(t *testing.T) {
	for _, verb := range []string{"is", "seems"} {
		clause := "it " + verb + " pretty clear that the garden is wet"
		for _, prefix := range []string{"", "I think "} {
			_, r := CheckEntailmentGate("1. " + prefix + clause + ".\n2. Therefore, " + prefix + clause + ". [1]")
			if !r.Passed {
				t.Errorf("verbatim %s%s: %s", prefix, clause, r.Message)
			}
			_, r = CheckEntailmentGate("1. " + prefix + clause + ".\n2. Therefore, the garden is wet. [1]")
			if r.Passed {
				t.Errorf("hedge became factive: %s%s", prefix, clause)
			}
		}
	}
	for _, clause := range []string{"it is pretty clear", "it seems pretty clear", "it is pretty clear that it is wet"} {
		_, r := CheckEntailmentGate("1. " + clause + ".\n2. Therefore, " + clause + ". [1]")
		if r.Passed {
			t.Errorf("referring it passed: %s", clause)
		}
	}
}

func TestV4795DefinitePPPrepositions(t *testing.T) {
	// design review: only of/about; with/on/for/from/to/in can attach to a substituted frame's verb.
	for _, prep := range []string{"with", "on", "for", "from", "to", "in"} {
		term := "the belief " + prep + " the book"
		_, r := CheckEntailmentGate("1. If X is a belief, then X is fallible.\n2. " + term + " is a belief.\n3. Therefore, " + term + " is fallible. [1,2]")
		if r.Passed {
			t.Errorf("%s must stay refused", term)
		}
	}
	for _, prep := range []string{"about"} {
		for _, tc := range []struct {
			head, object string
			valid        bool
		}{
			{"the belief", "the book", true},
			{"the belief", "Alice", true},
			{"a belief", "the book", false},
			{"the beliefs", "the book", false},
			{"the belief", "a book", false},
			{"the belief", "every book", false},
			{"the belief", "the book with the cover", false},
		} {
			term := tc.head + " " + prep + " " + tc.object
			_, r := CheckEntailmentGate("1. If X is a belief, then X is fallible.\n2. " + term + " is a belief.\n3. Therefore, " + term + " is fallible. [1,2]")
			if r.Passed != tc.valid {
				t.Errorf("%s: %s", term, r.Message)
			}
		}
	}
}

func TestV4795Hints(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4795_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct{ Text string }
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		number int
		rule   string
		hints  []string
	}{
		{9, "amb.conjunction-modifier", []string{"If (A) and (B) and (C), then D"}},
		{10, "cond.conditional_proof", []string{"strict-if", "hypothetical syllogism", "B, so if A then B", "State the chained conditional as its own premise"}},
		{11, "cond.modus_ponens", []string{"if and only if", "grouping ambiguity", "Restate the antecedent without the embedded biconditional"}},
		{12, "slot.value_singular", []string{"Coordinated adjectives", "two things"}},
		{13, "cond.disjunctive_syllogism", []string{"'if' or 'only if'", "no plain truth value", "Restate the disjunct without the conditional"}},
		{14, "cond.counterfactual_to_material", []string{"Drop 'would'", "state the conclusion with 'would' as a premise"}},
		{15, "comma.exact", []string{"Counterfactual transitivity fails", "State the combined counterfactual as its own premise"}},
	} {
		t.Run(fmt.Sprint(tc.number), func(t *testing.T) { v4795Hint(t, rows[tc.number-1].Text, tc.rule, tc.hints...) })
	}
}

func v4795Hint(t *testing.T, text, rule string, hints ...string) {
	t.Helper()
	report, r := CheckEntailmentGate(text)
	if r.Passed {
		t.Fatalf("unexpected VALID: %s", text)
	}
	for _, s := range report.Steps {
		if s.Refusal == nil || s.Refusal.Rule != rule {
			continue
		}
		for _, hint := range hints {
			if !strings.Contains(s.Refusal.Hint, hint) {
				t.Errorf("missing %q: %+v", hint, s.Refusal)
			}
		}
		return
	}
	t.Fatalf("missing rule %s: %s / %v", rule, r.Message, docRules(report))
}

func TestV4795ReducedHintRepros(t *testing.T) {
	t.Run("D8_exact_middle", func(t *testing.T) {
		v4795Hint(t, "1. If the gate were open, then the pond would be full.\n2. If the pond would be full, then the garden would be wet.\n3. Therefore, if the gate were open, then the garden would be wet. [1,2]", "comma.exact", "State the combined counterfactual as its own premise")
	})
	t.Run("D9_it_not_we_our", func(t *testing.T) {
		// design review D9 extension: expletive frames pass verbatim, but are never transparent to P.
		for _, frame := range []string{"It seems obvious that", "It is evident that", "It is likely that", "It is true that", "It is pretty clear that"} {
			_, r := CheckEntailmentGate("1. " + frame + " the garden is wet.\n2. Therefore, " + strings.ToLower(frame[:1]) + frame[1:] + " the garden is wet. [1]")
			if !r.Passed {
				t.Errorf("%s verbatim: %s", frame, r.Message)
			}
			if _, r := CheckEntailmentGate("1. " + frame + " the garden is wet.\n2. Therefore, the garden is wet. [1]"); r.Passed && frame != "It is true that" {
				t.Errorf("%s must not be transparent", frame)
			}
		}
		v4795Hint(t, "1. If Alice is tall, then she is strong.\n2. Alice is tall.\n3. Therefore, she is strong. [1,2]", "term.pronoun_cross_statement", "repeat that noun phrase", "declare its name")
		for _, clause := range []string{"We create lives in our galaxy", "Our galaxy is large"} {
			_, r := CheckEntailmentGate("1. " + clause + ".\n2. Therefore, " + clause + ". [1]")
			if !r.Passed {
				t.Errorf("we/our control: %s", r.Message)
			}
		}
	})
	t.Run("D10_how", func(t *testing.T) {
		v4795Hint(t, "1. Both (how close the star is matters) and (the gate is open).\n2. Therefore, the gate is open. [1]", "scope.clause_start", "starting with 'how'", "plain clause", "the star is close")
	})
	t.Run("D10_ing", func(t *testing.T) {
		v4795Hint(t, "1. Both (creating the map matters) and (the gate is open).\n2. Therefore, the gate is open. [1]", "opener.ing_frame", "sentence-initial -ing", "plain clause", "Bob creates the map")
	})
}

func TestV4795CoordinationHintIsDescriptionOnly(t *testing.T) {
	p := allStrictRules()
	if p.coordinatedAdjectives("Alpha and Beta") {
		t.Fatal("names misdiagnosed as coordinated adjectives")
	}
	if !p.coordinatedAdjectives("the location of the wide and old gardens") {
		t.Fatal("missed description coordination")
	}
}
