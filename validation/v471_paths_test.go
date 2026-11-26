package validation

import (
	"strings"
	"testing"
)

func TestV471DispatchAndProvenance(t *testing.T) {
	cases := []struct{ name, arg, rule string }{
		{"when", "1. When the lamp is lit, the room is warm.\n2. When the room is warm, the door is open.\n3. Therefore, when the lamp is lit, the door is open. [1,2]", "hypothetical_syllogism"},
		{"whenever", "1. Whenever the lamp is lit, the room is warm.\n2. Whenever the room is warm, the door is open.\n3. Therefore, whenever the lamp is lit, the door is open. [1,2]", "hypothetical_syllogism"},
		{"postposed", "1. The street is wet if the rain falls.\n2. Cars slow down if the street is wet.\n3. Therefore, if the rain falls, then cars slow down. [1,2]", "hypothetical_syllogism"},
		{"even-if", "1. Even if the lamp is lit, then the room is warm.\n2. Even if the room is warm, then the door is open.\n3. Therefore, if the lamp is lit, then the door is open. [1,2]", "hypothetical_syllogism"},
		{"bridge", "1. The lamp is lit.\n2. If [1], then the room is warm.\n3. If the room is warm, then the door is open.\n4. Therefore, if the lamp is lit, then the door is open. [2,3]", "hypothetical_syllogism"},
		{"necessitation", "1. Necessarily, if the lamp is lit, then the room is warm.\n2. Necessarily, the lamp is lit.\n3. Therefore, necessarily, the room is warm. [1,2]", "modus_ponens"},
		{"CF-indicative", "1. If the match had been struck, then the match would have lit.\n2. Therefore, if the match was struck, then the match lit. [1]", "counterfactual_to_material"},
		{"FOL-CP-imported-fact", "1. atom{\"warm\"}.\n| 2. Suppose atom{\"lit\"}.\n| 3. Therefore, atom{\"warm\"}. [1]\n4. Therefore, if (atom{\"lit\"}) then (atom{\"warm\"}). [2-3]", "fol_conditional_proof"},
		{"FOL-nested-MP", "1. If (atom{\"lit\"}) then (if (atom{\"open\"}) then (atom{\"warm\"})).\n2. atom{\"lit\"}.\n3. Therefore, if (atom{\"open\"}) then (atom{\"warm\"}). [1,2]", "fol_modus_ponens"},
		{"FOL-disjunction", "1. If (atom{\"lit\"}) then (atom{\"warm\"}).\n2. Therefore, (if (atom{\"lit\"}) then (atom{\"warm\"})) or (atom{\"open\"}). [1]", "fol_disjunction_introduction"},
		{"lemma-import", "1. The room is warm.\n2. Therefore, the room is warm. [1]\n| 3. Suppose the lamp is lit.\n| 4. Therefore, the room is warm. [2]\n5. Therefore, if the lamp is lit, then the room is warm. [3-4]", "conditional_proof"},
		{"bundle-import", "1. (If (atom{\"lit\"}) then (atom{\"warm\"})) and (atom{\"open\"}).\n2. Therefore, if (atom{\"lit\"}) then (atom{\"warm\"}). [1]\n| 3. Suppose atom{\"lit\"}.\n| 4. Therefore, atom{\"warm\"}. [2,3]\n5. Therefore, if (atom{\"lit\"}) then (atom{\"warm\"}). [3-4]", "fol_conditional_proof"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy := allStrictRules()
			if tc.name == "FOL-disjunction" || tc.name == "bundle-import" {
				_, legacy := CheckEntailmentGate(tc.arg)
				if legacy.Passed || !strings.Contains(legacy.Message, "scope.clause_start") {
					t.Fatal("lost legacy priority", legacy.Message)
				}
				// Exercise the conditional guard beneath the pre-existing scope refusal.
				policy = policy.without("scope.clause_start")
			}
			r, v := policy.CheckEntailmentGate(tc.arg)
			if v.Passed {
				t.Fatal("accepted")
			}
			for _, s := range r.Steps {
				if s.Refusal != nil && s.Refusal.Rule == "cond."+tc.rule {
					return
				}
			}
			t.Fatalf("want cond.%s: %s\n%+v", tc.rule, v.Message, r)
		})
	}
}
func TestV471ReplayAndOpaqueControls(t *testing.T) {
	for name, arg := range map[string]string{
		"derived-import":     "1. If the lamp is lit, then the room is warm.\n2. Therefore, if the lamp is lit, then the room is warm. [1]\n| 3. Suppose the lamp is lit.\n| 4. Therefore, the room is warm. [2,3]\n5. Therefore, if the lamp is lit, then the room is warm. [3-4]",
		"FOL-import":         "1. If (atom{\"lit\"}) then (atom{\"warm\"}).\n| 2. Suppose atom{\"lit\"}.\n| 3. Therefore, atom{\"warm\"}. [1,2]\n4. Therefore, if (atom{\"lit\"}) then (atom{\"warm\"}). [2-3]",
		"FOL-opaque":         "1. atom{\"if the lamp is lit then the room is warm\"}.\n2. Therefore, (atom{\"if the lamp is lit then the room is warm\"}) or (atom{\"open\"}). [1]",
		"CF-or":              "1. If the match had been struck, then the match would have lit.\n2. Therefore, either it is not the case that the match was struck or the match lit. [1]",
		"factual-replay":     "| 1. Suppose the lamp is lit and the room is warm.\n| 2. Therefore, the room is warm. [1]\n3. Therefore, if the lamp is lit and the room is warm, then the room is warm. [1-2]",
		"conditional-bundle": "1. If (atom{\"lit\"}) then (atom{\"warm\"}).\n2. If (atom{\"open\"}) then (atom{\"cold\"}).\n3. Therefore, (if (atom{\"lit\"}) then (atom{\"warm\"})) and (if (atom{\"open\"}) then (atom{\"cold\"})). [1,2]",
	} {
		t.Run(name, func(t *testing.T) {
			policy := allStrictRules()
			if name == "conditional-bundle" {
				policy = policy.without("scope.clause_start")
			}
			r, v := policy.CheckEntailmentGate(arg)
			if !v.Passed {
				t.Fatalf("%s %+v", v.Message, r)
			}
		})
	}
}
func TestV471KindsSurviveSubstitution(t *testing.T) {
	fs, _ := allStrictRules().legacyFOLReadings("Every cat is red")
	if len(fs) != 1 || !fs[0].children[0].materialGuard || condFormulaHas(fs[0]) {
		t.Fatal("categorical guard lost")
	}
	sub := folSub(fs[0], "$x", "ada")
	if condFormulaHas(sub) {
		t.Fatal("substitution erased guard kind")
	}
	f, err := parseFOL("every x is such that (if (x is a cat) then (x is red))")
	if err != nil || !condFormulaHas(f) {
		t.Fatal("explicit if lost", err)
	}
}
func TestV471LegacyRefusalPriority(t *testing.T) {
	arg := "1. If the lamp is lit, then the room is warm.\n2. If the room is warm, then the door is open.\n3. Therefore, if the lamp is lit, then the door is closed. [1,2]"
	r, v := CheckEntailmentGate(arg)
	if v.Passed {
		t.Fatal("bad chain passed")
	}
	for _, s := range r.Steps {
		if s.Refusal != nil && strings.HasPrefix(s.Refusal.Rule, "cond.") {
			t.Fatal("replaced legacy near miss")
		}
	}
}

func TestV471SingleConclusionAPI(t *testing.T) {
	a, v := ParseDefaultNumberedArgument("1. If the lamp is lit, then the room is warm.\n2. If the room is warm, then the door is open.\n3. Therefore, if the lamp is lit, then the door is open. [1,2]")
	if !v.Passed {
		t.Fatal(v.Message)
	}
	steps := map[int]NumberedArgumentStep{}
	for _, s := range a.Steps {
		steps[s.Number] = s
	}
	r := CheckConclusionStep(a.Steps[2], steps)
	if r.Passed || r.Refusal == nil || r.Refusal.Rule != "cond.hypothetical_syllogism" {
		t.Fatalf("%+v", r)
	}
}
func TestV471ReadingKinds(t *testing.T) {
	fs, _ := allStrictRules().legacyFOLReadings("Every cat is red")
	if !strings.Contains(readingFOL(fs[0]), "→") || strings.Contains(readingFOL(fs[0]), "⇒") {
		t.Fatal("material guard reading lost")
	}
	f, _ := parseFOL("if (Ada is red) then (Ada is warm)")
	if !strings.Contains(readingFOL(f), "⇒") {
		t.Fatal("indicative reading lost")
	}
}

func TestV471EncodingClients(t *testing.T) {
	cases := []struct{ name, arg, rule string }{
		{"counting-guard", "1. Exactly one cat is red.\n2. Ada is a cat and Ada is red.\n3. Therefore, every x is such that (if ((x is a cat) and (x is red)) then (x is identical to Ada)). [1,2]", "counting_definition"},
		{"counting-nested", "1. If at least one cat is red, then if the lamp is lit, then the room is warm.\n2. At least one cat is red.\n3. Therefore, if the lamp is lit, then the room is warm. [1,2]", "modus_ponens"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy := allStrictRules()
			if tc.name == "counting-guard" {
				_, legacy := CheckEntailmentGate(tc.arg)
				if legacy.Passed || !strings.Contains(legacy.Message, "identity.constant_sides") {
					t.Fatal("lost legacy priority", legacy.Message)
				}
				policy = policy.without("identity.constant_sides")
			}
			r, v := policy.CheckEntailmentGate(tc.arg)
			if v.Passed {
				t.Fatal("encoded material guard manufactured conditional")
			}
			for _, s := range r.Steps {
				if s.Refusal != nil && s.Refusal.Rule == "cond."+tc.rule {
					return
				}
			}
			t.Fatalf("missing %s: %s %+v", tc.rule, v.Message, r)
		})
	}
	// Shadow equality catches kind erasure inside conjunction projection and UI,
	// while keeping both kinds' ordinary factual detachment available.
	guard := fol("implies", fol("atom"), fol("bottom"))
	guard.materialGuard = true
	indicative := fol("implies", fol("atom"), fol("bottom"))
	p := fol("and", guard, fol("atom"))
	if folRule([]*folFormula{p}, indicative) != "conjunction elimination" {
		t.Fatal("fixture is not a legacy projection")
	}
	if folRule([]*folFormula{condTypedFormula(p)}, condTypedFormula(indicative)) != "" {
		t.Fatal("projection erased kind")
	}
}

func TestV471FalseAntecedentExplosion(t *testing.T) {
	arg := `1. It is not the case that atom{"lit"}.
| 2. Suppose atom{"lit"}.
| 3. Therefore, contradiction. [1,2]
| 4. Therefore, atom{"warm"}. [3]
5. Therefore, if (atom{"lit"}) then (atom{"warm"}). [2-4]`
	r, v := CheckEntailmentGate(arg)
	if v.Passed {
		t.Fatal("false antecedent introduced if")
	}
	for _, s := range r.Steps {
		if s.Refusal != nil && s.Refusal.Rule == "cond.fol_conditional_proof" {
			return
		}
	}
	t.Fatal(v.Message)
}
func TestV471LogicalTruthImport(t *testing.T) {
	arg := `| 1. Suppose (atom{"lit"}) and (it is not the case that atom{"lit"}).
| 2. Therefore, atom{"lit"}. [1]
| 3. Therefore, it is not the case that atom{"lit"}. [1]
| 4. Therefore, contradiction. [2,3]
5. Therefore, it is not the case that ((atom{"lit"}) and (it is not the case that atom{"lit"})). [1-4]
| 6. Suppose atom{"warm"}.
| 7. Therefore, it is not the case that ((atom{"lit"}) and (it is not the case that atom{"lit"})). [5]
8. Therefore, if (atom{"warm"}) then (it is not the case that ((atom{"lit"}) and (it is not the case that atom{"lit"}))). [6-7]`
	r, v := CheckEntailmentGate(arg)
	if !v.Passed {
		t.Fatalf("logical truth import refused: %s %+v", v.Message, r)
	}
}

func TestV471ExplosionControl(t *testing.T) {
	arg := `1. Contradiction.
2. Therefore, if (atom{"lit"}) then (atom{"warm"}). [1]`
	_, v := CheckEntailmentGate(arg)
	if !v.Passed {
		t.Fatal(v.Message)
	}
}
