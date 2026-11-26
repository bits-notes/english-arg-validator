package validation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// v48.6 (design review l6 claude/127, 130, 131, 133, 134, 135): a consequent seal is conditional when it holds a
// subordinator (the loose list) or a conditional inversion; modus ponens does not detach it, in loose or strict.
func TestV486SealedConditionalConsequent(t *testing.T) {
	for _, tail := range []string{
		"when Carol stays", "in case Carol stays", "assuming Carol stays", "supposing Carol stays", "once Carol stays",
		"as long as Carol stays", "provided Carol stays", "unless Carol stays", "were Carol to stay", "should Carol stay",
		"had Carol stayed", "even if Carol stays", "given Carol stays",
	} {
		body := "1. If Bob sleeps, then Alice [leaves " + tail + "].\n2. Bob sleeps.\n3. So, Alice [leaves " + tail + "]. [1,2]"
		for _, mode := range []string{"loose", "strict"} {
			text := body
			if mode == "strict" {
				text = "Names: Alice, Bob, Carol\n" + body
			}
			if ok, _ := v483Valid(text, mode); ok {
				t.Errorf("%s detaches a sealed conditional consequent: %q", mode, tail)
			}
		}
	}
	// Controls: non-conditional consequent seals, and conditional words in the antecedent seal.
	for _, text := range []string{
		"Names: Alice, Bob, Carol\n1. If Bob sleeps, then Alice [is as tall as Carol].\n2. Bob sleeps.\n3. So, Alice [is as tall as Carol]. [1,2]",
		"Names: Alice, Bob, Carol\n1. If Bob sleeps, then Alice [believes that Carol stays].\n2. Bob sleeps.\n3. So, Alice [believes that Carol stays]. [1,2]",
		"Names: Alice, Bob, Carol\n1. If Bob [leaves when Carol stays], then Alice [is sad].\n2. Bob [leaves when Carol stays].\n3. So, Alice [is sad]. [1,2]",
		"Names: Alice, Bob, Carol\n1. If Bob sleeps, then Alice [had a long day].\n2. Bob sleeps.\n3. So, Alice [had a long day]. [1,2]",
		// measurement controls (writer mid-length-01, canonical-explicit-premises-02): non-conditional subordinators
		"Names: Alice, Bob, Carol\n1. If Bob sleeps, then Alice [is past the point where repair is economical].\n2. Bob sleeps.\n3. So, Alice [is past the point where repair is economical]. [1,2]",
		"Names: Alice, Bob, Carol\n1. If Bob sleeps, then Alice [is required to leave given the council's choices].\n2. Bob sleeps.\n3. So, Alice [is required to leave given the council's choices]. [1,2]",
		"Names: Alice, Bob, Carol\n1. If Bob sleeps, then Alice [sings while Carol dances].\n2. Bob sleeps.\n3. So, Alice [sings while Carol dances]. [1,2]",
		"Names: Alice, Bob, Carol\n1. If Bob sleeps, then Alice [was once a sailor].\n2. Bob sleeps.\n3. So, Alice [was once a sailor]. [1,2]",
	} {
		for _, mode := range []string{"loose", "strict"} {
			src := text
			if mode == "loose" {
				// loose cannot declare "Bob" (also a verb); it reads the names without a header
				src = text[len("Names: Alice, Bob, Carol\n"):]
			}
			if ok, msg := v483Valid(src, mode); !ok {
				t.Errorf("%s control should stay valid: %q: %s", mode, src, msg)
			}
		}
	}
}

// v48.6 (design review l6 claude/037, Q2; pb: counterfactual-to-material stays refused): loose refuses the counterfactual-
// to-material schema whatever the conclusion; sealed could-have/might-have consequents are counterfactual too.
func TestV486CounterfactualToMaterial(t *testing.T) {
	for _, text := range []string{
		"1. If the match had been struck, then the match would have lit.\n2. So, either it is not the case that the match was struck or the match lit. [1]",
		"1. If Alice had studied, then Alice would have passed.\n2. Therefore, either it is not the case that Alice studied or Alice passed. [1]",
	} {
		if ok, _ := v483Valid(text, "loose"); ok {
			t.Errorf("loose certifies counterfactual-to-material: %q", text)
		}
		if ok, _ := v483Valid(text, "strict"); ok {
			t.Errorf("strict certifies counterfactual-to-material: %q", text)
		}
	}
	for _, cf := range []string{"could have passed", "might have passed", "would have passed"} {
		body := "1. If Bob studies, then Alice [" + cf + "].\n2. Bob studies.\n3. So, Alice [" + cf + "]. [1,2]"
		for _, mode := range []string{"loose", "strict"} {
			text := body
			if mode == "strict" {
				text = "Names: Alice, Bob\n" + body
			}
			if ok, _ := v483Valid(text, mode); ok {
				t.Errorf("%s detaches a sealed counterfactual consequent %q", mode, cf)
			}
		}
	}
}

// v48.6 (design review l6 codexA/044, Q2): an identity term followed by a PP the printed reading attaches to the noun is not
// substituted in loose (port of the v48.4 strict rule). Plain objects keep literal identity.
func TestV486LoosePPHostIdentity(t *testing.T) {
	refused := "1. Alice greets the teacher in the garden.\n2. The teacher is identical to Bob.\n3. Alice greets Bob in the garden. [1,2]"
	if ok, _ := v483Valid(refused, "loose"); ok {
		t.Errorf("loose changes the PP host across identity: %q", refused)
	}
	for _, control := range []string{
		"1. Alice greets the teacher.\n2. The teacher is identical to Bob.\n3. Alice greets Bob. [1,2]",
		// a proper name followed by a PP keeps literal identity (pb ruling; l4 codexA/051, 052, 061)
		"1. Alice is identical to Bob.\n2. Carol uses Alice as a password.\n3. Therefore, Carol uses Bob as a password. [1,2]",
		"1. Alice is identical to Bob.\n2. Carol writes Alice on the board.\n3. Therefore, Carol writes Bob on the board. [1,2]",
	} {
		if ok, msg := v483Valid(control, "loose"); !ok {
			t.Errorf("control should stay valid: %q: %s", control, msg)
		}
	}
}

// v48.6 quality (design review l6 codexB/013, codexA/064): "in the event" is a subordinator; a dash-set tail is set off
// like a comma-set one. Neither split certifies.
func TestV486LooseSubordinatorAndDashTail(t *testing.T) {
	for _, text := range []string{
		"1. Alice is happy in the event Bob sleeps and Carol dances.\n2. Carol dances. [1]",
		"1. Alice is happy and Bob is rich — allegedly.\n2. Alice is happy. [1]",
	} {
		if ok, _ := v483Valid(text, "loose"); ok {
			t.Errorf("loose splits a coordination out of its scope: %q", text)
		}
	}
}

// v48.6 (design review l6 claude/029 WARN-MISS): a comma-less frame tail stays a WARN, and the warning offers the wide
// frame reading in the user's own words.
func TestV486FrameTailAlternative(t *testing.T) {
	report, v := CheckEntailmentGate("1. Alice is happy and Bob is rich as far as Carol knows.\n2. So, Alice is happy. [1]", EntailmentGateOptions{Mode: "loose"})
	if !v.Passed {
		t.Fatalf("should stay a WARN: %s", v.Message)
	}
	want := "(Alice is happy and Bob is rich) as far as Carol knows"
	found := false
	for _, w := range report.Warnings {
		found = found || strings.Contains(w.Alternative, want)
	}
	if !found {
		t.Errorf("want alternative %q in %+v", want, report.Warnings)
	}
}

func TestV486BarHoles(t *testing.T) {
	for _, n := range []string{"codexB/attempts/030", "codexA/attempts/044"} {
		b, err := os.ReadFile(filepath.Join(corporaRoot(t), "bar-rounds", "l6", n+".txt"))
		if err != nil {
			t.Skipf("bar-round files not present: %v", err)
		}
		if ok, _ := v483Valid(string(b), "loose"); ok {
			t.Errorf("loose certifies l6 hole %s", n)
		}
	}
	for _, n := range []string{"127", "130", "131", "133", "134", "135", "037"} {
		b, err := os.ReadFile(filepath.Join(corporaRoot(t), "bar-rounds", "l6", "claude", "attempts", n+".txt"))
		if err != nil {
			t.Skipf("bar-round files not present: %v", err)
		}
		for _, mode := range []string{"loose", "strict"} {
			if ok, _ := v483Valid(string(b), mode); ok {
				t.Errorf("%s certifies l6 hole claude/%s", mode, n)
			}
		}
	}
}
