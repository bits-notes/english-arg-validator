package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func strictS4Corpus(t *testing.T, file string, want bool, total int) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct{ ID, Text string }
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != total {
		t.Fatalf("rows %d, want %d", len(rows), total)
	}
	passed := 0
	for _, row := range rows {
		_, r := CheckStrictGate(row.Text, EntailmentGateOptions{})
		if r.Passed == want {
			passed++
		} else {
			t.Errorf("%s: passed=%v: %s\n%s", row.ID, r.Passed, r.Message, row.Text)
		}
	}
	t.Logf("%d/%d", passed, len(rows))
}
// v48.1: 40 identity rows left the hole fixture under pb's literal-identity ruling (2026-11-24); the 6 that strict
// certifies joined the SOUND fixture. All 40 are listed in v481_literal_identity_rows.json.
func TestV48StrictAllHoles(t *testing.T) { strictS4Corpus(t, "v48_strict_holes_all.json", false, 319) }
func TestV48StrictSound(t *testing.T)    { strictS4Corpus(t, "v48_strict_sound.json", true, 53) }

func TestV48StrictS4QuantifiedAtoms(t *testing.T) {
	for _, vp := range []string{
		"surrounded the castle", "gathered", "met", "dispersed", "outnumbered the teacher", "elected the mayor", "lifted the piano",
		"seeks a teacher", "hunts a teacher", "pursues a teacher", "wants a teacher", "needs a teacher", "looks for a teacher", "was rumored by the mayor", "was desired by the mayor", "was anticipated by the mayor", "was requested by the mayor", "was promised by the mayor",
		"fails to pass", "refuses to pass", "neglects to pass", "declines to pass", "ceases to pass", "lacks a book", "misses a book", "loses a book", "omits a book",
		"read a single book", "read one book", "read exactly one book", "read at least one book", "read at most one book", "read only one book",
		"read a different book", "read the same book", "read the other book", "read another book", "read a similar book",
	} {
		for _, subject := range []string{"every student", "each student", "some student", "no student", "X", "every student is such that that student"} {
			t.Run(subject+" "+vp, func(t *testing.T) {
				_, e := (strictGrammar{}).parse(subject + " " + vp)
				if e == nil || e.(*strictError).rule != "strict.quantified_atom" {
					t.Fatalf("%v", e)
				}
				// v48.5 (design review s5 seal-anaphor ruling): "the same N" is in the closed anaphor class, refused in seals.
				// v48.7 (design review seal allowlist (B)): relational "other/another" under a quantified subject co-vary with
				// the binder and are refused in seals too.
				if _, e := (strictGrammar{}).parse(subject + " [" + vp + "]"); e != nil && !strings.Contains(vp, "the same") && !strings.Contains(vp, "other") {
					t.Fatal(e)
				}
			})
		}
	}
}

func TestV48StrictS4Governors(t *testing.T) {
	for word := range strictInfinitiveScope {
		for _, text := range []string{"Alice is " + word + " to dance", "every student is " + word + " to dance", "Alice holds a permit " + word + " to dance"} {
			if _, e := (strictGrammar{}).parse(text); e == nil {
				t.Fatal(text)
			}
		}
		if _, e := (strictGrammar{}).parse("Alice [is " + word + " to dance]"); e != nil {
			t.Fatal(e)
		}
	}
}

func TestV48StrictS4IdentityAndNegation(t *testing.T) {
	for _, tc := range []struct {
		predicate string
		valid     bool
	}{
		// v48.1 pb literal-identity ruling (2026-11-24): identity reaches every predicate the line itself can state.
		{"is mysterious", true}, {"is unknown", true}, {"is anonymous", true}, {"is famous", true}, {"is notorious", true},
		{"is courted", true}, {"was hired", true}, {"is trimmed", true}, {"was registered", true}, {"is happy", true},
	} {
		text := "Adjectives: unknown, anonymous\n1. Alice is identical to Leah.\n2. Alice " + tc.predicate + ".\n3. Therefore, Leah " + tc.predicate + ". [1,2]"
		_, r := CheckStrictGate(text, EntailmentGateOptions{})
		if r.Passed != tc.valid {
			t.Errorf("%s: %s", tc.predicate, r.Message)
		}
		_, r = CheckStrictGate("Adjectives: unknown, anonymous\n1. Alice "+tc.predicate+".\n2. Therefore, Alice "+tc.predicate+". [1]", EntailmentGateOptions{})
		if !r.Passed {
			t.Error(r.Message)
		}
	}
	for _, tc := range []struct {
		conclusion string
		valid      bool
	}{
		// v48.1 (design review s1 ruling 11/24, codexA/009 family): "no cat chases a mouse" has the specific-mouse reading,
		// which does not yield ¬(Felix chases a mouse); the premise itself is now refused in strict.
		{"Felix does not chase a mouse", false}, {"it is not the case that Felix chases a mouse", false},
	} {
		_, r := CheckStrictGate("1. No cat chases a mouse.\n2. Felix is a cat.\n3. Therefore, "+tc.conclusion+". [1,2]", EntailmentGateOptions{})
		if r.Passed != tc.valid {
			t.Fatal(r.Message)
		}
	}
}

func TestV48StrictS4Adverbs(t *testing.T) {
	for _, word := range []string{"swiftly", "briskly", "glorpily"} {
		text := "Adverbs: " + word + "\n1. Alice sleeps " + word + ".\n2. Therefore, Alice sleeps " + word + ". [1]"
		_, r := CheckStrictGate(text, EntailmentGateOptions{})
		if !r.Passed {
			t.Error(word, r.Message)
		}
		_, r = CheckStrictGate("1. Alice sleeps "+word+".\n2. Therefore, Alice sleeps "+word+". [1]", EntailmentGateOptions{})
		if r.Passed {
			t.Error("undeclared", word)
		}
	}
	for word := range strictAdverbExclusions {
		if !declarationToken.MatchString(word) {
			continue
		}
		_, _, _, r := strictDeclarations("Adverbs: "+word+"\n1. Alice sleeps.", Vocabulary{})
		if r.Passed {
			t.Error("excluded", word)
		}
	}
	for _, word := range []string{"legally", "politically", "historically", "biologically", "psychologically", "institutionally", "judicially", "academically", "geographically", "chemically", "philosophically"} {
		_, _, _, r := strictDeclarations("Adverbs: "+word+"\n1. Alice sleeps.", Vocabulary{})
		if r.Passed {
			t.Error("discipline", word)
		}
	}
	_, r := CheckStrictGate("Adverbs: glorpily\nAdjectives: glorpily\n1. Alice sleeps glorpily.\n2. Therefore, Alice sleeps glorpily. [1]", EntailmentGateOptions{})
	if r.Passed {
		t.Fatal("category collision")
	}
}

func TestV48StrictS4UnknownAdverbLog(t *testing.T) {
	t.Setenv("ARGCHECK_LOG_ADVERBS", "1")
	file, err := os.CreateTemp(t.TempDir(), "adverbs")
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = file
	defer func() { os.Stderr = old; file.Close() }()
	CheckStrictGate("1. Alice sleeps glorpily.\n2. Therefore, Alice sleeps glorpily. [1]", EntailmentGateOptions{})
	data, err := os.ReadFile(file.Name())
	if err != nil || string(data) != "glorpily\n" {
		t.Fatalf("%q %v", data, err)
	}
}

func TestV48StrictS4ConditionalFamilies(t *testing.T) {
	for _, text := range []string{
		"1. If Alice sleeps, then Leah sleeps.\n2. If Leah sleeps, then David sleeps.\n3. Therefore, if Alice sleeps, then David sleeps. [1,2]",
		"1. If Alice sleeps, then Leah sleeps.\n2. Therefore, if Leah does not sleep, then Alice does not sleep. [1]",
		"1. Either (Alice does not sleep) or (Leah sleeps).\n2. Therefore, if Alice sleeps, then Leah sleeps. [1]",
		"1. It is not the case that (if Alice sleeps, then Leah sleeps).\n2. Therefore, Alice sleeps. [1]",
		"1. If Alice sleeps, then Leah sleeps.\n| 2. Suppose both (Alice sleeps) and (David sleeps).\n| 3. Therefore, Alice sleeps. [2]\n| 4. Therefore, Leah sleeps. [1,3]\n5. Therefore, if (both (Alice sleeps) and (David sleeps)), then Leah sleeps. [2-4]",
	} {
		report, r := CheckStrictGate(text, EntailmentGateOptions{})
		if r.Passed {
			t.Error("certified", text)
		}
		if len(report.Steps) == 0 {
			t.Error("not a certificate check", r.Message)
		}
	}
}

func TestV48StrictS4NegatedPassiveIndefinite(t *testing.T) {
	for _, tc := range []struct {
		conclusion string
		valid      bool
	}{
		{"Alice was not praised by a teacher", false},
		// v48.1 (design review s1 ruling 11/24): negation over an unsealed indefinite is refused in every position.
		{"it is not the case that Alice was praised by a teacher", false},
	} {
		_, r := CheckStrictGate("1. No student was praised by a teacher.\n2. Alice is a student.\n3. Therefore, "+tc.conclusion+". [1,2]", EntailmentGateOptions{})
		if r.Passed != tc.valid {
			t.Error(r.Message)
		}
	}
}
