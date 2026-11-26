package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestV48StrictS2Holes(t *testing.T) {
	data, e := os.ReadFile("testdata/v48_strict_holes.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct{ ID, Text, Reason string }
	if e = json.Unmarshal(data, &rows); e != nil {
		t.Fatal(e)
	}
	refused := 0
	for _, r := range rows {
		t.Run(r.ID, func(t *testing.T) {
			_, got := CheckStrictGate(r.Text, EntailmentGateOptions{})
			if got.Passed {
				t.Errorf("certified hole: %s\n%s", r.Reason, r.Text)
			} else {
				refused++
			}
		})
	}
	t.Logf("%d/%d holes refused", refused, len(rows))
}

func TestV48StrictS2Productions(t *testing.T) {
	accepted := []string{
		"holds a badge", "passes", "enters the archive", "danced", "was happy", "was not happy", "did not dance",
		"is a badge holder", "relies on Alice", "depends on the teacher", "listens to Alice",
		"sleeps in the garden", "is happy in the garden", "was touched by the mayor", "is a portrait of Alice", "is a book about Alice",
		"sleeps in Paris", "sleeps on Monday", "sleeps at noon", "sleeps inside", "sleeps outside", "is alleged", "is a would-be artist", "is a so-called artist",
	}
	for _, adverb := range []string{"quickly", "slowly", "quietly", "loudly", "early", "late", "well", "badly", "alone", "together", "daily", "weekly"} {
		accepted = append(accepted, "sleeps "+adverb)
	}
	refused := []string{
		"is permitted to enter the archive",
		"is happy in the story", "is happy in Hamlet", "is happy in the main", "is happy on paper", "is happy under the constitution", "is happy in the report", "is happy in the world", "is happy in Bob's opinion",
		"is happy in the world of Hamlet", "is happy in Paris", "is happy near Alice", "is likely", "is probable", "is apparent", "is certain", "is sure", "is evident", "is obvious",
		"is likely to dance", "is unlikely to dance", "is liable to dance", "is apt to dance", "is bound to dance", "is sure to dance", "is certain to dance", "is set to dance", "is due to dance", "is expected to dance", "tends to dance", "has to dance", "ought to dance",
		"is a chance", "is odds", "is a bet", "is a likelihood", "is a prospect", "believes Alice", "thinks Alice", "knows Alice", "was pursued by the mayor", "was coveted by the mayor", "was craved by the mayor",
		"sleeps only", "sleeps just", "sleeps even", "sleeps merely", "sleeps simply", "sleeps purely", "sleeps also", "sleeps always", "sleeps often", "sleeps sometimes", "sleeps usually", "sleeps frequently", "sleeps apparently", "sleeps officially", "sleeps wildly", "sleeps reportedly", "sleeps never", "is more happy", "is less happy", "is taller than Alice", "is as happy as Alice", "holds two badges", "holds every badge", "will dance", "would dance", "says that Alice sleeps",
	}
	for _, group := range []struct {
		rows  []string
		valid bool
	}{{accepted, true}, {refused, false}} {
		for _, vp := range group.rows {
			t.Run(vp, func(t *testing.T) {
				text := "Names: Imani, Hamlet, Bob\n1. Imani " + vp + ".\n2. Therefore, Imani " + vp + ". [1]"
				_, r := CheckStrictGate(text, EntailmentGateOptions{})
				if r.Passed != group.valid {
					t.Fatalf("want %v: %s", group.valid, r.Message)
				}
			})
		}
	}
	t.Logf("%d production/exclusion rows", len(accepted)+len(refused))
}
func TestV48StrictS2Schematic(t *testing.T) {
	cases := []string{
		"1. If X is happy, then X sleeps.\n2. Alice is happy.\n3. Therefore, Alice sleeps. [1,2]",
		"1. X is happy.\n2. Therefore, Alice is happy. [1]",
		"1. If Y holds a badge, then Y [is permitted to enter the archive].\n2. Alice holds a badge.\n3. Therefore, Alice [is permitted to enter the archive]. [1,2]",
		"1. Z was happy.\n2. Therefore, Alice was happy. [1]",
		"1. W danced.\n2. Therefore, Alice danced. [1]",
	}
	for _, text := range cases {
		t.Run(text, func(t *testing.T) {
			_, r := CheckStrictGate(text, EntailmentGateOptions{})
			if !r.Passed {
				t.Fatal(r.Message)
			}
		})
	}
	g := strictGrammar{}
	r, e := g.parse("If Y likes X, then Z likes W")
	if e != nil {
		t.Fatal(e)
	}
	f := r.f
	for _, letter := range []string{"y", "x", "z", "w"} {
		if f.op != "every" || f.symbol != letter {
			t.Fatalf("closure order: %s", f.Render())
		}
		f = f.children[0]
	}
	round, e := g.parse(r.canonical)
	if e != nil || !folSame(round.f, r.f) {
		t.Fatalf("schematic canonical %s: %v", r.canonical, e)
	}
	_, bad := CheckStrictGate("Names: X\n1. X is happy.\n2. Therefore, Alice is happy. [1]", EntailmentGateOptions{})
	if bad.Passed {
		t.Fatal("declared name universally closed")
	}
}
func TestV48StrictS2Identity(t *testing.T) {
	for _, vp := range []string{"is happy", "touches Alice", "is famous", "is notorious", "is anonymous", "is a celebrity", "is a legend", "is a secret", "is popular", "is fictional"} {
		t.Run(vp, func(t *testing.T) {
			text := "Names: Zorbo, Quimby\nAdjectives: anonymous\n1. Zorbo is identical to Quimby.\n2. Zorbo " + vp + ".\n3. Therefore, Quimby " + vp + ". [1,2]"
			_, r := CheckStrictGate(text, EntailmentGateOptions{})
			want := true // v48.1 pb literal-identity ruling (2026-11-24): identity reaches any predicate
			if r.Passed != want {
				t.Fatalf("want %v: %s", want, r.Message)
			}
		})
	}
	for _, vp := range []string{"touches", "seeks", "mentions", "depicts"} {
		t.Run("object "+vp, func(t *testing.T) {
			_, r := CheckStrictGate("Names: Zorbo, Quimby\n1. Zorbo is identical to Quimby.\n2. Alice "+vp+" Zorbo.\n3. Therefore, Alice "+vp+" Quimby. [1,2]", EntailmentGateOptions{})
			// v48.1 pb literal-identity ruling + name objects as relational arguments: identity reaches any object.
			// "seeks" stays refused only because strict has no grammar for attitude predicates (line 2 itself fails).
			if r.Passed != (vp != "seeks") {
				t.Fatal(r.Message)
			}
		})
	}
}
func TestV48StrictS2DeclarationsAndTense(t *testing.T) {
	for _, text := range []string{
		// design review split (11/24): names drop only the homograph vetoes, so Bob and Reservoir are declarable as names.
		// A NOUN declaration keeps the full legacy vetoes ("Nouns: reservoir" is refused; see TestV48StrictDeclarationVetoes).
		"Names: Bob\n1. Bob is happy.\n2. Therefore, Bob is happy. [1]",
		"Names: Reservoir\n1. Reservoir is happy.\n2. Therefore, Reservoir is happy. [1]",
		"1. Alice did not dance.\n2. Therefore, it is not the case that Alice danced. [1]",
		"1. Alice was not happy.\n2. Therefore, it is not the case that Alice was happy. [1]",
	} {
		_, r := CheckStrictGate(text, EntailmentGateOptions{})
		if !r.Passed {
			t.Fatal(text, r.Message)
		}
	}
	for _, text := range []string{
		"Names: Happy\nAdjectives: happy\n1. Happy is happy.\n2. Therefore, Happy is happy. [1]",
		"Nouns: happy\n1. Alice is happy.\n2. Therefore, Alice is happy. [1]",
		"1. Alice danced.\n2. Therefore, Alice dances. [1]",
		"1. Alice was happy.\n2. Therefore, Alice is happy. [1]",
		"1. Alice is a blue.\n2. Alice is blue.\n3. Therefore, Alice is blue. [2]",
	} {
		_, r := CheckStrictGate(text, EntailmentGateOptions{})
		if r.Passed {
			t.Fatal("accepted", text)
		}
	}
}
func TestV48StrictS2PPRelaxedAndHints(t *testing.T) {
	text := "1. Every student is happy in the story.\n2. Alice is a student.\n3. Therefore, Alice is happy in the story. [1,2]"
	for _, relaxed := range []bool{false, true} {
		_, r := CheckStrictGate(text, EntailmentGateOptions{StrictPPRelaxed: relaxed})
		if r.Passed != relaxed {
			t.Fatalf("relaxed=%v: %s", relaxed, r.Message)
		}
	}
	for _, s := range []string{"Imani glorpifies a badge", "Imani is happy in the story", "Imani is happy and Alice sleeps"} {
		g := strictGrammar{vocabulary: Vocabulary{Names: []string{"Imani"}}}
		_, e := g.parse(s)
		if e == nil {
			t.Fatal("accepted", s)
		}
		hint := e.(*strictError).hint
		if strings.Contains(hint, "Bob") || strings.Contains(hint, "[predicate]") || !strings.Contains(strings.ToLower(hint), "imani") {
			t.Fatal(hint)
		}
	}
}

func TestV48StrictS2Morphology(t *testing.T) {
	for _, pair := range [][2]string{{"go", "went"}, {"run", "ran"}, {"write", "wrote"}, {"hold", "held"}, {"swim", "swam"}, {"glorpify", "glorpified"}} {
		text := "Verbs: glorpify\n1. Alice did not " + pair[0] + ".\n2. Therefore, it is not the case that Alice " + pair[1] + ". [1]"
		_, r := CheckStrictGate(text, EntailmentGateOptions{})
		if !r.Passed {
			t.Fatal(text, r.Message)
		}
	}
	for _, vp := range []string{"running", "gone", "written", "sleeps fast", "sleeps hard", "sleeps very", "sleeps straight"} {
		_, r := CheckStrictGate("1. Alice "+vp+".\n2. Therefore, Alice "+vp+". [1]", EntailmentGateOptions{})
		if r.Passed {
			t.Fatal("nonfinite verb or unapproved adverb accepted", vp)
		}
	}
}

func TestV48StrictS2MeasurementKeepsExclusions(t *testing.T) {
	for _, vp := range []string{"is likely in the story", "sleeps often in the report", "is happy in every story", "is as happy as Alice"} {
		_, r := CheckStrictGate("1. Alice "+vp+".\n2. Therefore, Alice "+vp+". [1]", EntailmentGateOptions{StrictPPRelaxed: true})
		if r.Passed {
			t.Fatal(vp)
		}
	}
}

func TestV48StrictS2FrameReasons(t *testing.T) {
	for _, tail := range []string{"in the story", "in Hamlet", "in the main", "on paper", "under the constitution", "in the report", "in the world", "in Bob's opinion"} {
		_, e := (strictGrammar{vocabulary: Vocabulary{Names: []string{"Bob", "Hamlet"}}}).parse("Alice is happy " + tail)
		if se, ok := e.(*strictError); !ok || se.rule != "strict.frame_pp" {
			t.Fatalf("%s: %v", tail, e)
		}
	}
}
func TestV48StrictS2CategoryUses(t *testing.T) {
	for _, text := range []string{
		"1. Alice is light.\n2. Alice holds a light.\n3. Therefore, Alice is light. [1]",
		"Names: Light\n1. Alice holds a light.\n2. Therefore, Alice holds a light. [1]",
	} {
		_, r := CheckStrictGate(text, EntailmentGateOptions{})
		// Either refusal is correct: the restored decl.name_collision catches a name/noun clash before the grammar does.
		if r.Passed || !strings.Contains(r.Message, "strict.ambiguous") && !strings.Contains(r.Message, "decl.name_collision") {
			t.Fatal(text, r.Message)
		}
	}
	for _, vp := range []string{"assumes Alice", "is assumed", "sleeps as quietly as Alice"} {
		_, r := CheckStrictGate("1. Alice "+vp+".\n2. Therefore, Alice "+vp+". [1]", EntailmentGateOptions{StrictPPRelaxed: true})
		if r.Passed {
			t.Fatal(vp)
		}
	}
	_, r := CheckStrictGate("1. Alice danced in 2024.\n2. Therefore, Alice danced in 2024. [1]", EntailmentGateOptions{})
	if !r.Passed {
		t.Fatal(r.Message)
	}
}

func TestV48StrictS2Places(t *testing.T) {
	for _, place := range []string{"Glorpville", "Glorp Valley", "Paris"} {
		text := "Places: " + place + "\n1. Alice sleeps in " + place + ".\n2. Therefore, Alice sleeps in " + place + ". [1]"
		_, r := CheckStrictGate(text, EntailmentGateOptions{})
		if !r.Passed {
			t.Fatal(text, r.Message)
		}
	}
}

func TestV48StrictS2SealedHints(t *testing.T) {
	report, r := CheckStrictGate("1. Alice is identical to Carol.\n2. Alice [is sought].\n3. Therefore, Carol [is sought]. [1,2]", EntailmentGateOptions{})
	if r.Passed {
		t.Fatal("opaque identity accepted")
	}
	hint := report.Steps[len(report.Steps)-1].Refusal.Hint
	if strings.Contains(hint, "Bob") || strings.Contains(hint, "[predicate]") || !strings.Contains(hint, "Carol") {
		t.Fatal(hint)
	}
}

func TestV48StrictS2DeclaredAliasConflict(t *testing.T) {
	_, r := CheckStrictGate("Verbs: glorp:glorps\nNouns: glorps\n1. Alice is happy.\n2. Therefore, Alice is happy. [1]", EntailmentGateOptions{})
	if r.Passed || !strings.Contains(r.Message, "strict.ambiguous") {
		t.Fatal(r.Message)
	}
}
