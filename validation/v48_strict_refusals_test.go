package validation

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestV48StrictRefusals(t *testing.T) {
	cases := []struct{ s, rule string }{
		{"Every student is happy and Bob is rich", "ungrouped"},
		{"Bob sleeps if Alice sleeps", "ungrouped"},
		{"Bob not happy", "ungrouped"},
		{"if Alice sleeps, then (Bob dances) and (Rex sleeps)", "ungrouped"},
		{"it is not the case that (Bob dances) or (Rex sleeps)", "ungrouped"},
		{"Alice sleeps if and only if Bob dances if and only if Rex sleeps", "ungrouped"},
		{"Bob glorpifies", "unknown_word"},
		{"Bob is splendidacious", "unknown_word"},
		{"every dragon is sought by Alice", "quantified_atom"},
		{"if Alice is home, then Bob will be home", "unsupported"},
		{"Bob'll dance", "unsupported"},
		{"Bob'd dance", "unsupported"},
		{"Bob wants Alice", "unsupported"},
		{"Bob knows Alice", "unsupported"},
		{"Bob thinks Alice", "unsupported"},
		{"Bob says Alice", "unsupported"},
		{"Bob can dance", "unsupported"},
		{"Bob must dance", "unsupported"},
		{"Bob may dance", "unsupported"},
		{"Bob dances only", "unsupported"},
		{"Bob dances just", "unsupported"},
		{"Bob dances merely", "unsupported"},
		{"Bob dances even", "unsupported"},
		{"Bob dances always", "unsupported"},
		{"Bob dances usually", "unsupported"},
		{"Bob dances often", "unsupported"},
		{"Bob dances wildly", "unsupported"},
		{"Bob likes 3 students", "unsupported"},
		{"most students dance", "unsupported"},
		{"many students dance", "unsupported"},
		{"few students dance", "unsupported"},
		{"several students dance", "unsupported"},
		{"all students dance", "unsupported"},
		{"both students dance", "unsupported"},
		{"students dance", "unsupported"},
		{"every students dances", "unsupported"},
		{"an artist dances", "unsupported"},
		{"Bob who sleeps dances", "unsupported"},
		{"Bob is taller than Alice", "unsupported"},
		{"Bob likes some student", "quantifier_position"},
		{"every student likes every teacher", "quantifier_position"},
		{"every student is not happy", "negated_quantified_subject"},
		{"no student does not dance", "negated_quantified_subject"},
		{"that student is happy", "unbound_anaphor"},
		{"Bob is identical to that student", "unbound_anaphor"},
		{"Bob", "parse"},
	}
	for _, tt := range cases {
		t.Run(tt.s, func(t *testing.T) {
			// Every premise must be checked, including an otherwise unused one.
			report, result := CheckStrictGate("1. "+tt.s+".\n2. Alice sleeps.\n3. Therefore, Alice sleeps. [2]", strictTestOptions())
			if result.Passed || len(report.Steps) == 0 {
				t.Fatalf("expected refusal, got %+v", result)
			}
			refusal := report.Steps[0].Refusal
			if refusal == nil || refusal.Rule != "strict."+tt.rule || refusal.Hint == "" || refusal.RuleSource != "strict" || refusal.Span.Step != 1 {
				t.Fatalf("expected %s, got %+v (%s)", tt.rule, refusal, result.Message)
			}
		})
	}
}
func TestV48StrictAmbiguity(t *testing.T) {
	for _, tt := range []struct {
		s     string
		names []string
	}{
		{"Bob likes Alice today", []string{"Bob", "Alice Today"}},
	} {
		g := strictGrammar{vocabulary: Vocabulary{Names: tt.names}}
		_, e := g.parse(tt.s)
		se, ok := e.(*strictError)
		if !ok || se.rule != "strict.ambiguous" || se.hint == "" {
			t.Fatalf("%s: expected defensive ambiguity refusal, got %v", tt.s, e)
		}
	}
	// Exercise the impossible-zero-candidate fallback independently.
	if _, e := strictOne(nil); e == nil {
		t.Fatal("empty candidate set accepted")
	}
}
func TestV48StrictAdditionalProductions(t *testing.T) {
	g := strictGrammar{vocabulary: Vocabulary{Names: []string{"Bob", "Emily"}, Adjectives: []string{"friendly"}, Verbs: []string{"glorp", "zip:zips"}}}
	for _, s := range []string{
		"every student is such that both (that student is happy) and (that student is rich)",
		"every student is such that if that student is happy, then that student is rich",
		"every student is such that that student is happy if and only if that student is rich",
		"every student is such that it is not the case that that student is rich",
		"some student is such that that student likes the teacher",
		"no student is such that some teacher likes that student",
		"Bob does not fly", "Bob is friendly", "Bob likes Emily",
		"Bob glorps", "Bob does not glorp", "Bob zips",
		"Bob is not a student", "Bob is not an artist", "Bob is happy near the garden",
		"Bob dances in Paris", "Bob dances at the garden", "Bob dances tomorrow",
		"Bob dances yesterday", "Bob dances tonight", "Bob dances now", "Bob dances then",
		"Bob dances indoors", "Bob dances outdoors", "Bob dances upstairs", "Bob dances downstairs",
		"Bob dances abroad", "Bob dances inside", "Bob dances outside", "Bob dances nearby", "Bob dances here", "Bob dances there",
		"\"every x is such that if x and y\"",
		"both (\"every x is such that x is happy\") and (Bob is happy)",
		"Bob [every x is such that atom{ and or ]",
	} {
		t.Run(s, func(t *testing.T) {
			r, e := g.parse(s)
			if e != nil {
				t.Fatal(e)
			}
			rr, e := g.parse(r.canonical)
			if e != nil || !folSame(r.f, rr.f) {
				t.Fatalf("%s roundtrip: %v", r.canonical, e)
			}
		})
	}
}
func TestV48StrictDeclarations(t *testing.T) {
	text := "Names: Bob\nNouns: glorp\nAdjectives: glorpish\nPlaces: Glorpville\nVerbs: glorpify, zip:zips\n1. Bob glorpifies in Glorpville.\n2. Therefore, either (Bob glorpifies in Glorpville) or (Bob is glorpish). [1]"
	report, r := CheckStrictGate(text, EntailmentGateOptions{})
	if !r.Passed {
		t.Fatal(r.Message)
	}
	if report.Declarations == nil || len(report.Declarations.Verbs) != 1 {
		t.Fatal("missing verb declaration usage", report.Declarations)
	}
	// New declarations remain additive to the legacy declaration transport.
	emitted, r := EmitDeclarationHeader("1. Alice zips.\n2. Therefore, Alice zips. [1]", Vocabulary{Verbs: []string{"zip:zips"}})
	if !r.Passed || !strings.Contains(emitted, "Verbs: zip:zips") {
		t.Fatal(emitted, r.Message)
	}
	for _, word := range []string{"will", "and", "know:knows", "zip:will"} {
		_, r := CheckStrictGate("Verbs: "+word+"\n1. Alice sleeps.\n2. Therefore, Alice sleeps. [1]", EntailmentGateOptions{})
		if r.Passed {
			t.Fatal("declared closed word", word)
		}
	}
}
func TestV48StrictNumberedSkeleton(t *testing.T) {
	for _, s := range []string{
		"1. Alice sleeps.\n3. Therefore, Alice sleeps. [1]",
		"1. Therefore, Alice sleeps.\n2. Therefore, Alice sleeps. [1]",
		"1. Alice sleeps.\n2. Therefore, Alice sleeps. [3]",
		"1. Alice sleeps.\n2. Therefore, Alice sleeps. [1,1]",
		"1. Alice sleeps.\n2. Therefore, Alice sleeps [1]",
		"1. Alice sleeps.\n2. Therefore, Alice sleeps. []",
		"| 1. Suppose Alice sleeps.\n| 2. Therefore, Alice sleeps. [1]\n3. Therefore, Alice sleeps. [2]",
	} {
		_, r := CheckStrictGate(s, EntailmentGateOptions{})
		if r.Passed {
			t.Fatalf("invalid skeleton passed: %s", s)
		}
	}
	_, r := CheckStrictGate("```text\nNames: Bob\n1. Bob [is happy].\n\n2. Therefore, Bob [is happy]. [1]\n```", EntailmentGateOptions{AllowSingleFencedBlock: true, AllowBlankLines: true})
	if !r.Passed {
		t.Fatal(r.Message)
	}
}
func TestV48StrictDetailsJSON(t *testing.T) {
	_, r := CheckStrictGate("1. Alice sleeps.\n2. Therefore, Alice sleeps. [1]", EntailmentGateOptions{})
	b, e := json.Marshal(r)
	if e != nil {
		t.Fatal(e)
	}
	var decoded map[string]any
	if e = json.Unmarshal(b, &decoded); e != nil {
		t.Fatal(e)
	}
	details := decoded["details"].(map[string]any)
	lines := details["lines"].([]any)
	steps := details["steps"].([]any)
	for _, line := range lines {
		m := line.(map[string]any)
		for _, key := range []string{"line", "fol", "canonical"} {
			if m[key] == nil {
				t.Fatal("missing", key)
			}
		}
	}
	for _, step := range steps {
		m := step.(map[string]any)
		for _, key := range []string{"step", "citations", "form", "paraphrase"} {
			if m[key] == nil {
				t.Fatal("missing", key)
			}
		}
	}
}
