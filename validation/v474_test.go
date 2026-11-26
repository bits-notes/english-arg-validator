package validation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV474R4Attempts(t *testing.T) {
	for _, id := range strings.Fields("027 030 035 039 043 075 092 094 097 098 037") {
		t.Run(id, func(t *testing.T) {
			team, rule := "claude", "amb.conjunction-modifier"
			if id == "037" {
				team, rule = "codexA", "amb.quantifier-order"
			}
			// v47.5: the hedge declaration veto is gone (pb: declarations are trusted stipulations);
			// 075 is still refused by the boundary rule.
			b, err := os.ReadFile(filepath.Join(corporaRoot(t), "bar-rounds", "r4", team, "attempts", id+".txt"))
			if err != nil {
				t.Fatal(err)
			}
			if id == "037" {
				v475Check(t, string(b), true, true, "")
			} else {
				v474Refused(t, string(b), rule)
			}
		})
	}
}
func v474Refused(t *testing.T, s, rule string) {
	t.Helper()
	report, r := CheckEntailmentGate(s)
	var refusal *StepRefusal
	for _, step := range report.Steps {
		if step.Refusal != nil && step.Refusal.Rule == rule {
			refusal = step.Refusal
		}
	}
	if f, ok := r.Details["refusal"].(StepRefusal); ok && f.Rule == rule {
		refusal = &f
	}
	if r.Passed || refusal == nil {
		t.Fatalf("want %s: %s", rule, r.Message)
	}
	if refusal.Span.Text == "" || refusal.Why == "" || refusal.Hint == "" || refusal.RuleSource == "" || len(refusal.AlsoRefuses) == 0 {
		t.Fatalf("incomplete refusal: %+v", refusal)
	}
}
func TestV474Controls(t *testing.T) {
	for _, s := range []string{
		"1. Alice is happy and (Bob is rich, as far as Cal knows) and Dan is tall.\n2. Therefore, Alice is happy. [1]",
		"1. Alice is reportedly happy and Bob is rich.\n2. Therefore, Bob is rich. [1]",
		"1. Alice is happy and Bob is rich and Dan is tall.\n2. Therefore, Alice is happy. [1]",
		"1. Every student read every book.\n2. Alice is a student.\n3. Therefore, Alice read every book. [1,2]",
	} {
		if _, r := CheckEntailmentGate(s); !r.Passed {
			t.Errorf("%s: %s", s, r.Message)
		}
	}
}
func TestV474Boundaries(t *testing.T) {
	for _, clause := range []string{
		"Alice is happy, mysteriously, and Bob is rich",
		"Alice is happy and Bob is rich (mysteriously) and Dan is tall",
		"Alice is happy and, mysteriously, Bob is rich and Dan is tall",
		"Alice is happy and Bob is rich, Supposedly, and Dan is tall",
	} {
		v474Refused(t, "1. "+clause+".\n2. Therefore, "+clause+". [1]", "amb.conjunction-modifier")
	}
}

// v47.5 removed the v47.4 adverb/hedge declaration veto: pb ruled that declarations are trusted
// stipulations, shown in the output, so a declared hedge word is read as declared. The original
// closed-class vetoes stay.
func TestV474Declarations(t *testing.T) {
	for _, category := range []string{"Names", "Nouns", "Adjectives"} {
		for _, word := range []string{"Supposedly", "reportedly", "quickly", "cheaply", "individually", "perhaps"} {
			if category == "Nouns" && word == "perhaps" {
				continue // refused by the older decl.singular_noun plural-shape veto, not by the removed hedge veto
			}
			if _, r := CheckEntailmentGate(category + ": " + word + "\n1. Alice is happy.\n2. Therefore, Alice is happy. [1]"); !r.Passed {
				t.Errorf("%s %s: %s", category, word, r.Message)
			}
		}
		for _, word := range []string{"every", "two", "not", "if"} {
			v474Refused(t, category+": "+word+"\n1. Alice is happy.\n2. Therefore, Alice is happy. [1]", "decl.closed_word")
		}
	}
}
func TestV474CountingBinders(t *testing.T) {
	for _, q := range []string{"exactly one", "at least two", "at most two", "no", "most", "few", "several", "many", "more than two", "fewer than two", "two", "2"} {
		if ambMixedQuantifiers("every student read " + q + " books") {
			t.Errorf("every-first counting binder refused: %s", q)
		}
	}
}
func TestV474HintRewrites(t *testing.T) {
	for _, s := range []string{
		"1. Every student is such that that student read exactly one book.\n2. Alice is a student.\n3. Therefore, Alice read exactly one book. [1,2]",
		"1. Exactly one book is such that every student read that book.\n2. Therefore, exactly one book is such that every student read that book. [1]",
	} {
		if _, r := CheckEntailmentGate(s); !r.Passed {
			t.Errorf("%s: %s", s, r.Message)
		}
	}
}
