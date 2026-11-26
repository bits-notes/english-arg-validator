package validation

import (
	"fmt"
	"strings"
	"testing"
)

func strictTestAtom(symbol string, terms ...string) *folFormula {
	return &folFormula{op: "atom", symbol: symbol, terms: terms}
}
func TestV48StrictGrammarTable(t *testing.T) {
	type row struct {
		s    string
		want *folFormula
		rule string
	}
	rows := []row{}
	// 180 independent lexical/production combinations with explicit expectations.
	for _, name := range []string{"Alice", "Bob", "Carol", "David", "Eve", "Frank"} {
		for _, adj := range []string{"happy", "rich", "tall", "young", "old"} {
			a := strictTestAtom("is/"+adj, strings.ToLower(name))
			rows = append(rows, row{name + " is " + adj, a, ""}, row{name + " is not " + adj, fol("not", a), ""})
			for _, q := range []string{"every", "each", "some", "no"} {
				x := strictTestAtom("is/"+adj, "$s0")
				kind, op := "every", "implies"
				if q == "some" {
					kind, op = "some", "and"
				}
				if q == "no" {
					x = fol("not", x)
				}
				f := fol(kind, fol(op, strictTestAtom("is/student", "$s0"), x))
				f.symbol = "$s0"
				// Names vary the other conjunct, so all table rows are distinct.
				rows = append(rows, row{"(" + q + " student is " + adj + ") and (" + name + " is " + adj + ")", fol("and", f, a), ""})
			}
		}
	}
	a := strictTestAtom("is/happy", "bob")
	b := strictTestAtom("sleeps", "alice")
	c := strictTestAtom("dances", "carol")
	rows = append(rows, []row{
		{"both (Bob is happy) and (Alice sleeps)", fol("and", a, b), ""},
		{"either (Bob is happy) or (Alice sleeps)", fol("or", a, b), ""},
		{"(Bob is happy) or (Alice sleeps)", fol("or", a, b), ""},
		{"(Bob is happy), (Alice sleeps), and (Carol dances)", fol("and", fol("and", a, b), c), ""},
		{"(Bob is happy), (Alice sleeps), or (Carol dances)", fol("or", fol("or", a, b), c), ""},
		{"if Bob is happy, then Alice sleeps", fol("implies", a, b), ""},
		{"Bob is happy if and only if Alice sleeps", fol("iff", a, b), ""},
		{"it is not the case that Bob is happy", fol("not", a), ""},
		{"Bob is a student", strictTestAtom("is/student", "bob"), ""},
		{"Bob is an artist", strictTestAtom("is/artist", "bob"), ""},
		{"Bob dances", strictTestAtom("dances", "bob"), ""},
		{"Bob does not dance", fol("not", strictTestAtom("dances", "bob")), ""},
		{"Bob likes Alice", strictTestAtom("likes", "bob", "alice"), ""},
		{"Bob does not like Alice", fol("not", strictTestAtom("likes", "bob", "alice")), ""},
		{"the student likes Bob", strictTestAtom("likes", "the_student", "bob"), ""},
		{"Bob likes the student", strictTestAtom("likes", "bob", "the_student"), ""},
		{"Bob dances in the garden", strictTestAtom("dances in the garden", "bob"), ""},
		{"Bob likes Alice today", strictTestAtom("likes today", "bob", "alice"), ""},
		{"Bob is happy tomorrow", strictTestAtom("is/happy tomorrow", "bob"), ""},
		{"Bob is a student in Paris", nil, "frame_pp"},
		{"Bob dances on Monday", strictTestAtom("dances on monday", "bob"), ""},
		{"Bob dances in May", strictTestAtom("dances in may", "bob"), ""},
		{"Bob dances here", strictTestAtom("dances here", "bob"), ""},
		{"Bob [is Sought  by Alice]", strictTestAtom("[is Sought  by Alice]", "bob"), ""},
		{"\"Bob is HAPPY and Alice isn't.\"", strictTestAtom("\"Bob is HAPPY and Alice isn't.\""), ""},
		{"Bob is identical to Alice", &folFormula{op: "equal", terms: []string{"bob", "alice"}}, ""},
		{"Bob is not identical to the student", fol("not", &folFormula{op: "equal", terms: []string{"bob", "the_student"}}), ""},
		{"Every student is happy and Bob is rich", nil, "ungrouped"},
		{"Bob is happy or Alice sleeps", nil, "ungrouped"},
		{"if Bob is happy then Alice sleeps", nil, "ungrouped"},
		{"Bob glorks", nil, "unknown_word"},
		{"Bob is glorky", nil, "unknown_word"},
		{"every glork is happy", nil, "unknown_word"},
		{"Glork is happy", nil, "unknown_word"},
		{"Bob dances wildly in the garden", nil, "unsupported"},
		{"Bob will dance", nil, "unsupported"},
		{"Bob believes Alice", nil, "unsupported"},
		{"Bob is the mayor", nil, "unsupported"},
		{"Bob dances often", nil, "unsupported"},
		{"Bob is taller than Alice", nil, "unsupported"},
		{"students dance", nil, "unsupported"},
		{"a student dances", nil, "unsupported"},
		{"every student is not happy", nil, "negated_quantified_subject"},
		{"some student does not dance", nil, "negated_quantified_subject"},
		{"Bob likes every student", nil, "quantifier_position"},
		{"Bob likes that student", nil, "unbound_anaphor"},
		{"Bob", nil, "parse"},
		{"every student is such that \"TEXT\"", nil, "sealed_substitution"},
		{"Bob dances home", strictTestAtom("dances home", "bob"), ""},
	}...)
	for i, tt := range rows {
		t.Run(fmt.Sprintf("%03d_%s", i, tt.s), func(t *testing.T) {
			g := strictGrammar{vocabulary: Vocabulary{Names: []string{"Bob", "Carol", "Eve", "Frank"}}}
			if tt.rule == "ambiguous" {
				g.vocabulary.Names = append(g.vocabulary.Names, "Home")
			}
			got, e := g.parse(tt.s)
			if tt.rule != "" {
				se, ok := e.(*strictError)
				if !ok || se.rule != "strict."+tt.rule || se.hint == "" {
					t.Fatalf("want %s, got %v", tt.rule, e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if !folSame(got.f, tt.want) {
				t.Fatalf("formula: got %s want %s", got.f.Render(), tt.want.Render())
			}
			if got.f.Render() != tt.want.Render() {
				t.Fatal("render differs")
			}
			round, e := g.parse(got.canonical)
			if e != nil || !folSame(got.f, round.f) {
				t.Fatalf("round trip %q: %v", got.canonical, e)
			}
		})
	}
	t.Logf("%d grammar table rows", len(rows))
}
func TestV48StrictBinders(t *testing.T) {
	g := strictGrammar{}
	r, e := g.parse("every student is such that some teacher likes that student")
	if e != nil {
		t.Fatal(e)
	}
	x, y := "$s0", "$s1"
	inner := fol("some", fol("and", strictTestAtom("is/teacher", y), strictTestAtom("likes", y, x)))
	inner.symbol = y
	want := fol("every", fol("implies", strictTestAtom("is/student", x), inner))
	want.symbol = x
	if !folSame(r.f, want) {
		t.Fatalf("got %s", r.f.Render())
	}
	rr, e := g.parse(r.canonical)
	if e != nil || !folSame(r.f, rr.f) {
		t.Fatal("round trip", e)
	}
	// v48.2 (design review, s2 codexA/046): two "student" binders in scope make "that student" ambiguous; refused, not
	// bound innermost.
	if _, e = g.parse("every student is such that some student is such that that student likes that student"); e == nil || !strings.Contains(e.Error(), "strict.ambiguous") {
		t.Fatal("same-noun binders should be refused as strict.ambiguous", e)
	}
}
func TestV48StrictExplicit(t *testing.T) {
	s := "every x is such that every y is such that every z is such that if x outranks y and y outranks z then x outranks z"
	g := strictGrammar{}
	_, e := g.parse(s)
	if se, ok := e.(*strictError); !ok || se.rule != "strict.ungrouped" {
		t.Fatal(e)
	}
	f, e := (strictRules{}).parseFOLScopeMode(s, map[string]bool{}, true, false)
	if e != nil {
		t.Fatal(e)
	}
	canonical := (strictRules{}).renderFOL(f)
	r, e := g.parse(canonical)
	if e != nil || !folSame(f, r.f) {
		t.Fatalf("%s: %v", canonical, e)
	}
}
