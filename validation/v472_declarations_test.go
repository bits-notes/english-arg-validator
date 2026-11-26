package validation

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"
)

const v472NameArgument = "1. If X sleeps, then X rests.\n2. Schmingus Flerbbus sleeps.\n3. Therefore, Schmingus Flerbbus rests. [1,2]"

func TestV472NamesAndLibrary(t *testing.T) {
	if _, r := CheckEntailmentGate(v472NameArgument); r.Passed {
		t.Fatal("unlisted name passed")
	}
	input := "Names: Schmingus, Flerbbus\n" + v472NameArgument
	for _, kind := range []string{BuiltinNumberedArgumentSyntax, BuiltinEntailmentGate} {
		r := Validate(context.Background(), BuiltinSpec(kind), input)
		if !r.Passed {
			t.Fatalf("%s: %+v", kind, r)
		}
		if r.Details["declarations"] == nil {
			t.Fatal("missing visibility")
		}
		spec := BuiltinSpec(kind)
		spec.Options = json.RawMessage(`{"declarations":{"names":["Schmingus,Flerbbus"]}}`)
		if r := Validate(context.Background(), spec, v472NameArgument); !r.Passed {
			t.Fatalf("options %s: %+v", kind, r)
		}
	}
	report, r := CheckEntailmentGate(v472NameArgument, EntailmentGateOptions{Declarations: Vocabulary{Names: []string{"Schmingus", "Flerbbus"}}})
	if !r.Passed || report.Declarations == nil {
		t.Fatalf("gate options: %+v %+v", report, r)
	}
	parsed, r := ParseScopedNumberedArgumentAllowingNoConclusions(input)
	if !r.Passed {
		t.Fatal(r)
	}
	steps := map[int]NumberedArgumentStep{}
	for _, s := range parsed.Steps {
		steps[s.Number] = s
	}
	if r := CheckConclusionStep(parsed.Steps[2], steps); !r.Passed {
		t.Fatalf("parsed step API: %+v", r)
	}
}

func TestV472HeaderGrammarAndUnion(t *testing.T) {
	body, v, d, r := ParseDeclarations("nAmEs: Schmingus\nNouns: Quuxtron\nADJECTIVES: Glorpy-blue\nPlural nouns: Flurben\nNames: Flerbbus\n"+v472NameArgument, Vocabulary{Names: []string{"Schmingus,Flerbbus"}})
	if !r.Passed || body != v472NameArgument || len(v.Names) != 2 || v.Nouns[0] != "quuxtron" || v.Adjectives[0] != "glorpy-blue" || len(d.Unused) != 3 {
		t.Fatalf("%+v %+v %+v", v, d, r)
	}
	emitted, r := EmitDeclarationHeader("Names: Schmingus\n"+v472NameArgument, Vocabulary{Names: []string{"Flerbbus"}})
	if !r.Passed || strings.Count(emitted, "Names:") != 1 {
		t.Fatalf("%s %+v", emitted, r)
	}
	if _, r := CheckEntailmentGate(emitted); !r.Passed {
		t.Fatal(r)
	}
	for _, prefix := range []string{"Names: A B", "Names: 1A", "Names: -Ab", "Names: Ab-", "Names: Ab--Cd", "Names:", "Names: Alice,", "Things: Alice", "hello"} {
		if _, r := CheckEntailmentGate(prefix + "\n" + v472NameArgument); r.Passed {
			t.Errorf("accepted %q", prefix)
		}
	}
	if _, r := CheckEntailmentGate("1. Alice sleeps.\nNames: Schmingus\n2. Alice sleeps. [1]"); r.Passed {
		t.Fatal("late header")
	}
	if _, r := CheckEntailmentGate("```text\n"+emitted+"```", EntailmentGateOptions{AllowSingleFencedBlock: true}); !r.Passed {
		t.Fatal(r)
	}
}

func TestV472DeclarationVetoes(t *testing.T) {
	for _, category := range []string{"Names", "Nouns", "Adjectives", "Plural nouns"} {
		for _, word := range []string{"majority", "group", "it", "every", "two", "may", "their", "and", "not", "first", "twenty-first", "must", "true", "raining", "set", "lot", "number", "bunch", "plenty", "most", "few", "several", "team", "crowd"} {
			_, r := CheckEntailmentGate(category + ": " + word + "\n1. Alice sleeps.\n2. Alice sleeps. [1]")
			if r.Passed || r.Details["rule"] != "decl.closed_word" || r.Details["notes"] == nil {
				t.Errorf("%s %s: %+v", category, word, r)
			}
		}
	}
	for _, word := range []string{"people", "police", "water", "dogs"} {
		_, r := CheckEntailmentGate("Nouns: " + word + "\n1. Alice sleeps.\n2. Alice sleeps. [1]")
		if r.Passed || !strings.HasPrefix(r.Message, "decl.") {
			t.Errorf("noun %s: %+v", word, r)
		}
	}
	for _, tc := range []struct{ header, body, rule string }{
		{"Names: Robots", "1. Robots sleep.\n2. Robots sleep. [1]", "decl.name_plural"},
		{"Names: Green", "1. Green is green.\n2. Green is green. [1]", "decl.name_collision"},
		{"Names: Dog", "1. Dog sees the dog.\n2. Dog sees the dog. [1]", "decl.name_collision"},
		{"Names: Flurben\nPlural nouns: flurben", "1. Flurben sleep.\n2. Flurben sleep. [1]", "decl.name_plural"},
		{"Nouns: quuxtron\nPlural nouns: quuxtron", "1. Alice sleeps.\n2. Alice sleeps. [1]", "decl.singular_noun"},
	} {
		_, r := CheckEntailmentGate(tc.header + "\n" + tc.body)
		if r.Passed || r.Details["rule"] != tc.rule {
			t.Errorf("%s: %+v", tc.header, r)
		}
	}
}

func TestV472VocabularyAndClosedSemantics(t *testing.T) {
	noun := "1. If X sleeps, then X rests.\n2. The quuxtron sleeps.\n3. The quuxtron rests. [1,2]"
	adj := strings.ReplaceAll(noun, "quuxtron", "glorpy blue quuxtron")
	for _, tc := range []struct{ header, body string }{{"Nouns: quuxtron", noun}, {"Nouns: quuxtron\nAdjectives: glorpy", adj}} {
		if _, r := CheckEntailmentGate(tc.body); r.Passed {
			t.Fatal("control passed")
		}
		if _, r := CheckEntailmentGate(tc.header + "\n" + tc.body); !r.Passed {
			t.Fatalf("%s: %+v", tc.header, r)
		}
	}
	for _, body := range []string{
		"1. If X sleeps, then X rests.\n2. A Schmingus sleeps.\n3. A Schmingus rests. [1,2]",
		"1. If it sleeps, then Schmingus rests.\n2. It sleeps.\n3. Schmingus rests. [1,2]",
		"1. If X sleeps, then X rests.\n2. Schmingus and Flerbbus sleep.\n3. Schmingus and Flerbbus rest. [1,2]",
		"1. If Schmingus sleeps, then if Flerbbus sleeps, then Alice rests.\n2. Schmingus sleeps.\n3. If Flerbbus sleeps, then Alice rests. [1,2]",
		"1. Alice and Bob are glorpy.\n2. Alice and Bob are glorpy. [1]",
		"1. It is glorpy that Alice sleeps.\n2. It is glorpy that Alice sleeps. [1]",
	} {
		if _, r := CheckEntailmentGate("Names: Schmingus, Flerbbus\nAdjectives: glorpy\n" + body); r.Passed {
			t.Errorf("bypassed guard: %s", body)
		}
	}
	p := allStrictRules()
	p.vocabulary = &Vocabulary{Adjectives: []string{"glorpy"}, PluralNouns: []string{"flurben"}}
	if !p.isAdjective("glorpy") || ambDistributiveAdjectives["glorpy"] {
		t.Fatal("distributive list changed")
	}
	if !containsV472(p.ambDetect("Some flurben sleep"), "amb.some-plural") {
		t.Fatal("declared plurals not detected")
	}
	if containsV472(ambDetect("Some flurben sleep"), "amb.some-plural") {
		t.Fatal("global vocabulary leaked")
	}
}
func containsV472(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func TestV472VisibilityAndIsolation(t *testing.T) {
	_, r := CheckEntailmentGate("Names: Schmingus, Flerbbus, Unusedname\n" + v472NameArgument)
	d, _ := r.Details["declarations"].(*DeclarationReport)
	if !r.Passed || d == nil || len(d.Names) != 2 || len(d.Unused) != 1 || r.Details["warnings"] == nil {
		t.Fatalf("%+v %+v", r, d)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			header := ""
			if i%2 == 0 {
				header = "Names: Schmingus, Flerbbus\n"
			}
			_, r := CheckEntailmentGate(header + v472NameArgument)
			if r.Passed != (i%2 == 0) {
				t.Errorf("cross-call contamination %d %+v", i, r)
			}
		}(i)
	}
	wg.Wait()
}

func TestV472Probes(t *testing.T) {
	data, err := os.ReadFile("testdata/v472_probes.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID       string `json:"id"`
		Argument string `json:"argument"`
		Passed   bool   `json:"passed"`
		Rule     string `json:"rule"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			_, r := CheckEntailmentGate(tc.Argument)
			encoded, _ := json.Marshal(r)
			if r.Passed != tc.Passed || tc.Rule != "" && !strings.Contains(string(encoded), tc.Rule) {
				t.Fatalf("%+v", r)
			}
		})
	}
}

func TestV472Propagation(t *testing.T) {
	for _, body := range []string{
		"1. X is wet if X is cold.\n2. Schmingus Flerbbus is cold.\n3. Schmingus Flerbbus is wet. [1,2]",
		"1. If X sleeps, then X rests.\n| 2. Suppose Schmingus Flerbbus sleeps.\n| 3. Schmingus Flerbbus rests. [1,2]\n4. If Schmingus Flerbbus sleeps, then Schmingus Flerbbus rests. [2-3]",
	} {
		input := "Names: Schmingus, Flerbbus\n" + body
		report, r := CheckEntailmentGate(input, EntailmentGateOptions{StrictNotes: true})
		if report.Declarations == nil {
			t.Fatal("missing report declarations")
		}
		if strings.Contains(body, "Suppose") {
			if r.Passed || !strings.Contains(r.Message, "cond.conditional_proof") || !report.Steps[0].Passed {
				t.Fatalf("scope failed to retain lexical context or conditional guard: %+v", r)
			}
		} else if !r.Passed {
			t.Fatalf("%s: %+v", body, r)
		}
		arg, r := ParseScopedNumberedArgumentAllowingNoConclusions(input)
		if !r.Passed {
			t.Fatal(r)
		}
		if arg.Declarations == nil {
			t.Fatal("parsed metadata missing")
		}
	}
	arg, r := ParseScopedNumberedArgumentAllowingNoConclusions("Names: Schmingus, Flerbbus\n" + v472NameArgument)
	if !r.Passed {
		t.Fatal(r)
	}
	if report := GateNumberedArgument(arg); !report.Passed || report.Declarations == nil {
		t.Fatalf("parsed gate: %+v", report)
	}
}

func TestV472OnlyTightensPlurals(t *testing.T) {
	p := allStrictRules()
	p.vocabulary = &Vocabulary{PluralNouns: []string{"flurben", "dog"}}
	for _, s := range []string{"Some flurben sleep", "The flurben lifted the piano", "The dog that Alice sees sleeps", "Some dogs sleep", "Two boxes are heavy"} {
		before, after := ambDetect(s), p.ambDetect(s)
		for _, id := range before {
			if !containsV472(after, id) {
				t.Errorf("declaration removed %s from %s", id, s)
			}
		}
	}
	if p.frameDegreeAdjectiveClause([]string{"Purely", "blue", "flurben", "sleep"}) {
		t.Fatal("plural declaration opened a positive parse route")
	}
	// Generated semantic vetoes include words outside the handwritten lists.
	for _, word := range []string{"money", "probabilities", "says", "former", "thirteenth", "thirtieth"} {
		_, _, _, r := ParseDeclarations("Nouns: "+word+"\n1. Alice sleeps.", Vocabulary{})
		if r.Passed || r.Details["rule"] != "decl.closed_word" {
			t.Errorf("missing existing exclusion %s: %+v", word, r)
		}
	}
}

func TestV472AlphabeticNames(t *testing.T) {
	for _, name := range []string{"Schmingus-Flerbbus", "Schmïngus", "Élodie"} {
		body := strings.ReplaceAll(v472NameArgument, "Schmingus Flerbbus", name)
		_, r := CheckEntailmentGate("Names: " + name + "\n" + body)
		if !r.Passed {
			t.Errorf("alphabetic name %s: %+v", name, r)
		}
	}
}

func TestV472PluralDeclarationPreservesCapitalVeto(t *testing.T) {
	for _, word := range []string{"Quux", "QuuX"} {
		body := "1. If X sleeps, then X rests.\n2. The " + word + " dog sleeps.\n3. The " + word + " dog rests. [1,2]"
		for _, header := range []string{"", "Plural nouns: " + strings.ToLower(word) + "\n"} {
			if _, r := CheckEntailmentGate(header + body); r.Passed {
				t.Fatalf("capital modifier veto lost: %s%s", header, body)
			}
		}
	}
}
