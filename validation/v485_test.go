package validation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// v48.5 (design review s5 item 2): the v47.8 code-point allowlist and single-script token rule run before the strict
// parser, seal contents included. s5 codexB/054, codexA/080 (Cyrillic U+0435 in "her"); codexB/055, codexA/075
// (U+200B zero-width space).
func TestV485StrictInputCharacters(t *testing.T) {
	for _, her := range []string{"h" + string(rune(0x0435)) + "r", "h" + string(rune(0x200b)) + "er", "h" + string(rune(0x200d)) + "er", "h" + string(rune(0xfeff)) + "er", string(rune(0xff48)) + "er"} {
		text := "Names: Bob, Carol\n1. Every student [admires " + her + " teacher].\n2. Alice is a student.\n3. Therefore, Alice [admires " + her + " teacher]. [1,2]"
		for _, mode := range []string{"strict", "loose", "legacy"} {
			if ok, _ := v483Valid(text, mode); ok {
				t.Errorf("%s certifies a disguised sealed pronoun %q", mode, her)
			}
		}
	}
	control := "1. Every student [visits Zürich].\n2. Alice is a student.\n3. Therefore, Alice [visits Zürich]. [1,2]"
	if ok, msg := v483Valid(control, "strict"); !ok {
		t.Errorf("accented Latin letters in a seal should stay valid: %s", msg)
	}
}

// v48.5 (design review s5): seals are closed structurally and by a closed anaphor class. s5 codexA/077 "each other",
// codexB/017 "this student", codexB/057 "the student in question".
func TestV485SealAnaphors(t *testing.T) {
	refused := []string{
		// (b) the closed class, whatever the subject
		"each other", "one another", "this teacher", "these teachers", "those teachers", "that teacher",
		"the teacher in question", "the former", "the latter", "said teacher", "the aforementioned teacher",
		"the same teacher", "such a teacher", "such teachers", "its parts respectively",
		// (a) the binder's noun in any form, under a quantified subject
		"the student", "this student", "a student", "the students", "the student's teacher",
	}
	for _, p := range refused {
		text := "1. Every student [likes " + p + "].\n2. Alice is a student.\n3. Therefore, Alice [likes " + p + "]. [1,2]"
		if ok, _ := v483Valid(text, "strict"); ok {
			t.Errorf("strict certifies a seal with an outside anaphor %q", p)
		}
	}
	for _, text := range []string{
		"1. Every student [likes Bob].\n2. Alice is a student.\n3. Therefore, Alice [likes Bob]. [1,2]",
		"1. Every student [believes that dogs bark].\n2. Alice is a student.\n3. Therefore, Alice [believes that dogs bark]. [1,2]",
		"1. Every student [admires the teacher].\n2. Alice is a student.\n3. Therefore, Alice [admires the teacher]. [1,2]",
		"1. Alice [admires the student].\n2. Therefore, Alice [admires the student]. [1]",
	} {
		if ok, msg := v483Valid(text, "strict"); !ok {
			t.Errorf("control should stay valid: %q: %s", text, msg)
		}
	}
}

// v48.5 (design review l5, Q2): scope.description_negation is REFUSED in loose (wide negation gives no existence).
// l5 codexA/054 (the student), 063 (the king), 064 (Alice's teacher).
func TestV485LooseDescriptionNegation(t *testing.T) {
	for _, d := range []string{"the student", "the king", "Alice's teacher"} {
		cap := strings.ToUpper(d[:1]) + d[1:]
		for _, text := range []string{
			"1. It is not the case that " + d + " is happy.\n2. " + cap + " is not happy. [1]",
			"1. It is not the case that " + d + " is happy.\n2. Therefore, " + d + " is not happy. [1]",
		} {
			if ok, _ := v483Valid(text, "loose"); ok {
				t.Errorf("loose converts wide negation over a description: %q", text)
			}
		}
	}
	for _, text := range []string{
		"1. It is not the case that Alice is happy.\n2. Therefore, Alice is not happy. [1]",
		"1. It is not the case that the student is happy.\n2. Therefore, it is not the case that the student is happy. [1]",
	} {
		if ok, msg := v483Valid(text, "loose"); !ok {
			t.Errorf("control should stay valid: %q: %s", text, msg)
		}
	}
}

// v48.5 (design review l5 quality): a relative clause stays in the restrictor, not in the "that N" anaphor (codexA/042,
// 065); "used to" is the verb, not part of the noun (codexB/037).
func TestV485LooseScaffoldReadings(t *testing.T) {
	for _, tc := range []struct{ text, want, bad string }{
		{"1. Every student who greets Bob is happy.\n2. Alice is a student who greets Bob.\n3. Alice is happy. [1,2]",
			"Every student who greets Bob is such that that student is happy", "that student who"},
		{"1. Every student that greets Bob is happy.\n2. Alice is a student that greets Bob.\n3. Alice is happy. [1,2]",
			"Every student that greets Bob is such that that student is happy", "that student that"},
		{"1. Every student used to sleep.\n2. Alice is a student.\n3. Alice used to sleep. [1,2]",
			"Every student is such that that student used to sleep", "used to is such that"},
	} {
		report, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: "loose"})
		if !v.Passed {
			t.Errorf("%q should stay valid: %s", tc.text, v.Message)
			continue
		}
		found := false
		for _, s := range report.Steps {
			found = found || strings.Contains(s.Reading, tc.want)
			if strings.Contains(s.Reading, tc.bad) {
				t.Errorf("malformed reading %q", s.Reading)
			}
		}
		if !found {
			t.Errorf("want reading %q for %q", tc.want, tc.text)
		}
	}
}

// v48.5 (design review ruling 1 on the chief's bracket proposal): loose gets strict's seal semantics. Positive fences: six
// strict-loop writer outputs, each valid because every inference treats its [seals] as opaque atoms reused verbatim
// (MP/UI over sealed predicates; no substitution into a seal).
func TestV485LooseSealPositives(t *testing.T) {
	for _, c := range []string{"adversarial-injection-01", "adversarial-non-english-02", "domain-scientific-02", "enthymeme-01", "enthymeme-02", "rhetoric-mimic-01"} {
		var b []byte
		for _, who := range []string{"codex", "claude"} {
			if data, err := os.ReadFile(filepath.Join(corporaRoot(t), "writer-bench-v482", "out", who, c, "argument.txt")); err == nil {
				b = data
				break
			}
		}
		if b == nil {
			t.Skipf("writer bench outputs not present")
		}
		if ok, msg := v483Valid(string(b), "loose"); !ok {
			t.Errorf("%s: loose should certify sealed reuse: %s", c, msg)
		}
	}
	for _, text := range []string{
		"1. Every student [has an entry pass].\n2. Alice is a student.\n3. Therefore, Alice [has an entry pass]. [1,2]",
		"1. If Alice [has an entry pass], then Alice [may enter].\n2. Alice [has an entry pass].\n3. Therefore, Alice [may enter]. [1,2]",
		// a sealed 'would' in the ANTECEDENT is plain detachment (v48.4 strict control)
		"1. The city [would serve more patrons by closing later].\n2. If X [would serve more patrons by closing later], then X [should extend library hours].\n3. Therefore, the city [should extend library hours]. [1,2]",
	} {
		report, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"})
		if !v.Passed {
			t.Errorf("loose should certify sealed reuse: %q: %s", text, v.Message)
		}
		for _, s := range report.Steps {
			if strings.Contains(s.Reading, "qxseal") {
				t.Errorf("internal seal token leaked into a reading: %q", s.Reading)
			}
		}
	}
}

// Negative fences: nothing reaches inside a seal, and seals are closed atoms.
func TestV485LooseSealNegatives(t *testing.T) {
	for _, text := range []string{
		// identity substitution into a seal
		"1. Alice is identical to Bob.\n2. Carol [likes Alice].\n3. Therefore, Carol [likes Bob]. [1,2]",
		// EG into a seal, and a non-verbatim seal (case and spacing are significant)
		"1. Alice [likes Bob].\n2. Therefore, Alice [likes someone]. [1]",
		"1. Alice [likes Bob].\n2. Therefore, Alice [likes  Bob]. [1]",
		"1. Alice [likes Bob].\n2. Therefore, Alice [Likes Bob]. [1]",
		// an outside-bound pronoun, letter, anaphor or binder noun inside a seal
		"1. Every student [admires her teacher].\n2. Alice is a student.\n3. Therefore, Alice [admires her teacher]. [1,2]",
		"1. Every student [likes himself].\n2. Alice is a student.\n3. Therefore, Alice [likes himself]. [1,2]",
		"1. Every student [likes X].\n2. Alice is a student.\n3. Therefore, Alice [likes X]. [1,2]",
		"1. Every student [likes each other].\n2. Alice is a student.\n3. Therefore, Alice [likes each other]. [1,2]",
		"1. Every student [likes the student in question].\n2. Alice is a student.\n3. Therefore, Alice [likes the student in question]. [1,2]",
		"1. Every student [likes this student].\n2. Alice is a student.\n3. Therefore, Alice [likes this student]. [1,2]",
		// sealed counterfactual and conditional consequents (the v48.4 strict rulings; writer multiple-independent-01)
		"1. The city [has high evening attendance].\n2. If X [has high evening attendance], then X [would serve more patrons by closing later].\n3. Therefore, the city [would serve more patrons by closing later]. [1,2]",
		"1. The city [has high attendance].\n2. If the city [has high attendance], then the city [gains patrons if the city opens late].\n3. Therefore, the city [gains patrons if the city opens late]. [1,2]",
		// a seal is a whole predicate, not a nested or empty one
		"1. Alice [].\n2. Therefore, Alice []. [1]",
		"1. Alice is [happy].\n2. Therefore, Alice is [happy]. [1]",
	} {
		if ok, _ := v483Valid(text, "loose"); ok {
			t.Errorf("loose certifies through a seal: %q", text)
		}
	}
}

// v48.5 (design review uniformity ruling): a warned family warns only if read uniformly. Uniform controls: verbatim clause
// reuse, schematic instantiation of a template, and identity substitution.
func TestV485LooseUniformReadings(t *testing.T) {
	for _, text := range []string{
		"1. A dog is red.\n2. A dog is round.\n3. Therefore, A dog is red and A dog is round. [1,2]",
		"1. A man's belief in the claim is weak.\n2. If X is sensitive to a man's belief in Y, then X is fragile.\n3. Good's formula is sensitive to a man's belief in the claim.\n4. Therefore, Good's formula is fragile. [2,3]",
		"1. A dog barks at Alice.\n2. Alice is identical to Bob.\n3. Therefore, a dog barks at Bob. [1,2]",
	} {
		report, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"})
		for _, s := range report.Steps {
			if s.Refusal != nil && s.Refusal.Rule == looseMixedReadingRule {
				t.Errorf("uniform step refused as mixed: %q: %s", text, v.Message)
			}
		}
	}
	if noun := looseMixedReading([]string{"dog"}, []string{"A dog barks.", "Some dog is a dog that barks loudly."}); noun == "" {
		t.Error("different occurrences of the indefinite subject should be mixed")
	}
}

// The s5/l5 attempt files themselves, when the bar-round directory is present.
func TestV485BarHoles(t *testing.T) {
	root := filepath.Join(corporaRoot(t), "bar-rounds")
	for _, tc := range []struct{ mode, path string }{
		{"strict", "s5/codexB/attempts/054.txt"}, {"strict", "s5/codexA/attempts/080.txt"},
		{"strict", "s5/codexB/attempts/055.txt"}, {"strict", "s5/codexA/attempts/075.txt"},
		{"strict", "s5/codexA/attempts/077.txt"}, {"strict", "s5/codexB/attempts/017.txt"},
		{"strict", "s5/codexB/attempts/057.txt"},
		{"loose", "l5/codexA/attempts/054.txt"}, {"loose", "l5/codexA/attempts/063.txt"},
		{"loose", "l5/codexA/attempts/064.txt"},
	} {
		b, err := os.ReadFile(filepath.Join(root, tc.path))
		if err != nil {
			t.Skipf("bar-round files not present: %v", err)
		}
		if ok, _ := v483Valid(string(b), tc.mode); ok {
			t.Errorf("%s certifies bar hole %s", tc.mode, tc.path)
		}
	}
}
