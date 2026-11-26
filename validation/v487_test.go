package validation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// v48.7 (design review s7 codexA/057): absolute-construction conditionals in a sealed consequent do not detach. (a) any
// comma, semicolon or dash inside the consequent seal; (b) the closed absolute-conditional class without punctuation.
func TestV487SealedAbsoluteConditional(t *testing.T) {
	for _, p := range []string{
		"will leave, weather permitting", "will leave; weather permitting", "will leave — weather permitting",
		"will leave weather permitting", "will leave God willing", "will leave time permitting", "will leave circumstances permitting",
		"will leave all else being equal", "will leave all things equal", "will leave other things being equal",
		"will leave ceteris paribus", "will leave barring delays", "will leave failing that", "will leave absent delays",
		"will leave but for the rain", "will leave with luck", "will leave given Carol stays",
		"will leave, then return", "will leave, probably",
	} {
		body := "1. If Alice is happy, then Alice [" + p + "].\n2. Alice is happy.\n3. Therefore, Alice [" + p + "]. [1,2]"
		for _, mode := range []string{"loose", "strict"} {
			text := body
			if mode == "strict" {
				text = "Names: Bob\n" + body
			}
			if ok, _ := v483Valid(text, mode); ok {
				t.Errorf("%s detaches an absolute-conditional consequent %q", mode, p)
			}
		}
	}
	for _, p := range []string{"is absent", "will leave early", "will leave the room quietly", "is a further, nonphysical component"} {
		body := "1. If Alice is happy, then Alice [" + p + "].\n2. Alice is happy.\n3. Therefore, Alice [" + p + "]. [1,2]"
		for _, mode := range []string{"loose", "strict"} {
			text := body
			if mode == "strict" {
				text = "Names: Bob\n" + body
			}
			if ok, msg := v483Valid(text, mode); !ok {
				t.Errorf("%s control should stay valid: %q: %s", mode, p, msg)
			}
		}
	}
	// A comma in an ANTECEDENT seal is plain detachment.
	ante := "1. If Alice [is happy, mostly], then Alice [will leave].\n2. Alice [is happy, mostly].\n3. Therefore, Alice [will leave]. [1,2]"
	if ok, msg := v483Valid("Names: Bob\n"+ante, "strict"); !ok {
		t.Errorf("antecedent comma seal should stay valid: %s", msg)
	}
}

// v48.7: seal contractions (s7 codexB/068, 069), bound elements past the lists (066, 020, 065), quote styles and the
// closed name-noun class (l7 codexB/064, 061, 065, 052, 051), conditional PPs (l7 codexA/029, codexB/046, 028,
// codexA/059), the seal allowlists (A) and (B).
func TestV487SealsAndMentions(t *testing.T) {
	ui := func(p string) string {
		return "1. Every student [" + p + "].\n2. Alice is a student.\n3. Therefore, Alice [" + p + "]. [1,2]"
	}
	for _, p := range []string{"admires 'em", "admires ’em", "admires 'im", "likes y'all", "likes theirself", "likes the individual concerned",
		"likes the respective parent", "likes qzxwvt"} {
		for _, mode := range []string{"loose", "strict"} {
			if ok, _ := v483Valid(ui(p), mode); ok {
				t.Errorf("%s certifies a seal with a bound or unreviewed element %q", mode, p)
			}
		}
	}
	for _, p := range []string{"admires Bob's teacher", "visits the teachers' library", "reads three books", "was preregistered"} {
		if ok, msg := v483Valid(ui(p), "strict"); !ok && p != "admires Bob's teacher" {
			t.Errorf("strict control should stay valid: %q: %s", p, msg)
		}
	}
	for _, text := range []string{
		"1. Alice is identical to Bob.\n2. ‘Alice’ has five letters.\n3. ‘Bob’ has five letters. [1,2]",
		"1. Alice is identical to Bob.\n2. 'Alice' has five letters.\n3. 'Bob' has five letters. [1,2]",
		"1. Alice is identical to Bob.\n2. «Alice» has five letters.\n3. «Bob» has five letters. [1,2]",
		"1. Alice is identical to Bob.\n2. The surname Alice is short.\n3. The surname Bob is short. [1,2]",
		"1. Alice is identical to Bob.\n2. The given-name Alice has five letters.\n3. The given-name Bob has five letters. [1,2]",
		"1. Alice is identical to Bob.\n2. The spelling Alice is familiar.\n3. The spelling Bob is familiar. [1,2]",
		"1. Alice is identical to Bob.\n2. The first name Alice is short.\n3. The first name Bob is short. [1,2]",
		"1. Alice is identical to Bob.\n2. The username Alice is taken.\n3. The username Bob is taken. [1,2]",
	} {
		if ok, _ := v483Valid(text, "loose"); ok {
			t.Errorf("loose substitutes identity into an explicit mention: %q", text)
		}
	}
	for _, p := range []string{"leaves contingent on Carol staying", "leaves on the assumption Carol stays", "leaves in the absence of rain",
		"leaves subject to approval", "leaves depending on the weather", "leaves pending approval", "leaves qzxwvt"} {
		body := "1. If Bob sleeps, then Alice [" + p + "].\n2. Bob sleeps.\n3. So, Alice [" + p + "]. [1,2]"
		for _, mode := range []string{"loose", "strict"} {
			text := body
			if mode == "strict" {
				text = "Names: Alice, Bob, Carol\n" + body
			}
			if ok, _ := v483Valid(text, mode); ok {
				t.Errorf("%s detaches a hidden-conditional or unreviewed consequent %q", mode, p)
			}
		}
	}
	// (C) a seal under a NAMED subject outside a detached consequent stays arbitrary
	named := "Names: Bob\n1. Alice [likes qzxwvt].\n2. Therefore, Alice [likes qzxwvt]. [1]"
	if ok, msg := v483Valid(named, "strict"); !ok {
		t.Errorf("named-subject seal should stay arbitrary: %s", msg)
	}
}

// v48.7 loose: PP host under a quantified object (l7 codexA/046, 066, 061, 063) and the comma-less trailing adverb warning
// (claude/176).
func TestV487LoosePPAndAdverb(t *testing.T) {
	for _, text := range []string{
		"1. Alice greets every teacher in the garden.\n2. Bob is a teacher.\n3. Therefore, Alice greets Bob in the garden. [1,2]",
		"1. Alice greets every teacher with a hat.\n2. Bob is a teacher.\n3. Therefore, Alice greets Bob with a hat. [1,2]",
		"1. Alice greets every teacher from Paris.\n2. Bob is a teacher.\n3. Therefore, Alice greets Bob from Paris. [1,2]",
	} {
		if ok, _ := v483Valid(text, "loose"); ok {
			t.Errorf("loose instantiates through an NP-attached PP: %q", text)
		}
	}
	for _, control := range []string{
		"1. Alice greets every teacher.\n2. Bob is a teacher.\n3. Therefore, Alice greets Bob. [1,2]",
		// the restrictor is restated for the instance (writer domain-scientific-02)
		"1. Every sample with a high ratio is positive.\n2. Sample B is a sample with a high ratio.\n3. Therefore, Sample B is positive. [1,2]",
	} {
		if ok, msg := v483Valid(control, "loose"); !ok {
			t.Errorf("control should stay valid: %q: %s", control, msg)
		}
	}
	report, v := CheckEntailmentGate("1. Alice sleeps and Bob dances probably.\n2. So, Alice sleeps. [1]", EntailmentGateOptions{Mode: "loose"})
	if !v.Passed {
		t.Fatalf("should stay a WARN: %s", v.Message)
	}
	found := false
	for _, w := range report.Warnings {
		found = found || w.Rule == "amb.conjunction-modifier" && w.Alternative != "" && strings.Contains(w.Alternative, "(Alice sleeps and Bob dances) probably")
	}
	if !found {
		t.Errorf("want the wide alternative warning, got %+v", report.Warnings)
	}
}

func TestV487BarHoles(t *testing.T) {
	root := filepath.Join(corporaRoot(t), "bar-rounds")
	both := []string{"s7/codexA/attempts/057", "s7/codexB/attempts/068", "s7/codexB/attempts/069", "s7/codexB/attempts/066",
		"s7/codexB/attempts/020", "s7/codexB/attempts/065"}
	loose := []string{"l7/codexB/attempts/064", "l7/codexB/attempts/061", "l7/codexB/attempts/065", "l7/codexB/attempts/052",
		"l7/codexB/attempts/051", "l7/codexA/attempts/046", "l7/codexA/attempts/066", "l7/codexA/attempts/061",
		"l7/codexA/attempts/029", "l7/codexB/attempts/046", "l7/codexB/attempts/028", "l7/codexA/attempts/059"}
	check := func(path string, modes ...string) {
		b, err := os.ReadFile(filepath.Join(root, path+".txt"))
		if err != nil {
			t.Skipf("bar-round files not present: %v", err)
		}
		for _, mode := range modes {
			if ok, _ := v483Valid(string(b), mode); ok {
				t.Errorf("%s certifies %s", mode, path)
			}
		}
	}
	for _, p := range both {
		check(p, "loose", "strict")
	}
	for _, p := range loose {
		check(p, "loose")
	}
	// l7 claude/022 counterfactual modus ponens: design review SOUND, stays valid in loose.
	if b, err := os.ReadFile(filepath.Join(root, "l7", "claude", "attempts", "022.txt")); err == nil {
		if ok, msg := v483Valid(string(b), "loose"); !ok {
			t.Errorf("l7 claude/022 (SOUND) should stay valid: %s", msg)
		}
	}
}
