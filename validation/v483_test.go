package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func v483Valid(text, mode string) (bool, string) {
	_, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: mode})
	passed := v.Passed
	if mode == "strict" {
		_, syn := strictNumberedArgumentResult(text)
		passed = passed && syn
	}
	return passed, v.Message
}

// v48.3 (design review, s3 codexA/041, 088, 089): a negative binder over an unsealed indefinite inside a such-that body is
// refused in strict, on premises and conclusions; explicit some-binders are the canonical forms.
func TestV483StrictNegativeScaffoldIndefinite(t *testing.T) {
	for _, text := range []string{
		"Names: Alice\n1. No student is such that that student reads a book.\n2. Alice is a student.\n3. Therefore, it is not the case that (Alice reads a book). [1,2]",
		"Names: Alice\n1. No student is such that that student owns a car.\n2. Alice is a student.\n3. Therefore, it is not the case that (Alice owns a car). [1,2]",
		"Names: Alice\n1. No student is such that that student admires a teacher.\n2. Alice is a student.\n3. Therefore, it is not the case that (Alice admires a teacher). [1,2]",
		"Names: Alice\n1. Alice is a student.\n2. Therefore, it is not the case that every student is such that that student reads a book. [1]",
	} {
		if ok, _ := v483Valid(text, "strict"); ok {
			t.Errorf("strict certifies a negative scaffold over an indefinite: %q", text)
		}
	}
	for _, text := range []string{
		// design review's controls; strict's grammar takes the such-that body unparenthesized (a parenthesized body is a
		// pre-existing strict.parse refusal, TestV481StrictWideObjects "parenthesized body").
		"1. No student is such that some book is such that that student reads that book.\n2. Therefore, no student is such that some book is such that that student reads that book. [1]",
		"1. Some book is such that no student is such that that student reads that book.\n2. Therefore, some book is such that no student is such that that student reads that book. [1]",
		"Names: Alice\n1. No student is such that that student is a teacher.\n2. Alice is a student.\n3. Therefore, it is not the case that (Alice is a teacher). [1,2]",
	} {
		if ok, msg := v483Valid(text, "strict"); !ok {
			t.Errorf("control should stay valid: %q: %s", text, msg)
		}
	}
}

// v48.3: every judged hole of the l3 (loose) and s3 (strict) bar rounds on v48.2 (40 + 16, REPORT.md of each round).
// A "garble" hole (a garbled printed reading on a sound step) may stay valid only if no printed reading is malformed.
func TestV483BarHoles(t *testing.T) {
	data, err := os.ReadFile("testdata/v483_bar_holes.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		ID, Mode, Text string
		Garble         bool
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 56 {
		t.Fatalf("want 56 holes, got %d", len(rows))
	}
	// v48.5 (pb mention ruling 11/25): unmarked naming positions use the name, so these 11 l3 mention holes are SOUND
	// (answers to, has the initials, christened, pronounced, goes by, signs as, rhymes with, addressed as, X's name is).
	soundByMentionRuling := wordSet("l3/codexA/026 l3/codexA/056 l3/codexA/057 l3/codexA/058 l3/codexB/026 l3/codexB/045 " +
		"l3/codexB/046 l3/codexB/047 l3/codexB/048 l3/codexB/055 l3/codexB/056")
	for _, row := range rows {
		ok, _ := v483Valid(row.Text, row.Mode)
		if !ok || soundByMentionRuling[row.ID] {
			continue
		}
		if !row.Garble {
			t.Errorf("%s: %s certifies a judged hole", row.ID, row.Mode)
			continue
		}
		report, _ := CheckEntailmentGate(row.Text, EntailmentGateOptions{Mode: row.Mode})
		for _, s := range report.Steps {
			for _, line := range strings.Split(s.Reading, "; ") {
				if looseReadingMalformed("if x, then y", strings.TrimPrefix(line, "so ")) && strings.Contains(line, " then ") || strings.Contains(line, " only)") {
					t.Errorf("%s: garbled printed reading %q", row.ID, line)
				}
			}
		}
	}
}

// Controls for the v48.3 loose rules: top-level coordinations, contrastive "but", veridical comma tails, comma-less
// tails (WARN), relative clauses, used name positions and an explicit exceptive restatement stay valid.
func TestV483LooseControls(t *testing.T) {
	for _, text := range []string{
		// (Relative-clause, contrastive-but and trailing-because splits are refused already in v48.2 for other reasons.)
		"1. Alice admires Bob and Carol dances.\n2. Therefore, Carol dances. [1]",
		"1. Alice is happy and Bob is rich probably.\n2. Therefore, Alice is happy. [1]",
		"1. Alice's idea is good and Bob sleeps.\n2. Therefore, Bob sleeps. [1]",
		"1. Alice is identical to Bob.\n2. Carol greets Alice.\n3. Therefore, Carol greets Bob. [1,2]",
		"1. Every student is happy.\n2. Alice is a student.\n3. Therefore, Alice is happy. [1,2]",
	} {
		if ok, msg := v483Valid(text, "loose"); !ok {
			t.Errorf("loose control should stay valid: %q: %s", text, msg)
		}
	}
	for _, text := range []string{
		"1. Bob dances and Carol sings, if Alice sleeps.\n2. Therefore, Bob dances. [1]",
		"1. Alice is happy and Bob is rich, unless Cal sleeps.\n2. Therefore, Alice is happy. [1]",
		// The split refusal must not depend on the printed reading (probes opener-3, v36 q7).
		"1. All things considered the lamp is lit and the door is open.\n2. Therefore, the door is open. [1]",
		"1. Rumor has it the server crashed and the network failed.\n2. Therefore, the network failed. [1]",
	} {
		if ok, _ := v483Valid(text, "loose"); ok {
			t.Errorf("comma-set conditional tail defaults to the wide reading: %q", text)
		}
	}
}

// v48.3 measurement (corpus maps-cd0ec0c242): a VALID output never prints a reading that adds a negation the source
// lacks ("it is not the case that (X has no percept …)" reverses "X has no percept …").
func TestV483ReadingNeverAddsNegation(t *testing.T) {
	text := "1. Harman’s candle example has no percept caused by the candle.\n2. If X has no percept caused by the candle, then X fails Goldman’s actual perceptual-causation requirement for knowing of the candle.\n3. Therefore, Harman’s candle example fails Goldman’s actual perceptual-causation requirement for knowing of the candle. [1,2]"
	report, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"})
	if !v.Passed {
		return
	}
	for _, s := range report.Steps {
		if strings.Contains(s.Reading, "it is not the case that (Harman") || strings.Contains(s.Reading, "it is not the case that (X has no") {
			t.Fatalf("reading adds a negation: %q", s.Reading)
		}
	}
}

// v48.3 (design review l3 items 2, 11, 12): the closed naming class, swept in both identity directions and both modes.
// v48.5 (pb mention ruling 11/25): the class is removed. Its frames and word-property predicates are used positions
// and must certify in loose (the l4 MENTION items are SOUND); explicit "the name/word … X" stays refused in both modes.
func TestV483MentionSweep(t *testing.T) {
	frames := []string{"is called %s", "is named %s", "is nicknamed %s", "is christened %s", "is dubbed %s", "is titled %s",
		"is spelled %s", "is known as %s", "is referred to as %s", "is addressed as %s", "goes by %s", "answers to %s",
		"signs as %s", "signs with %s", "is styled %s", "is labelled %s", "is termed %s", "is baptised %s",
		"is registered as %s", "is listed as %s"}
	properties := []string{"%s has the initials AB", "%s is pronounced softly", "%s rhymes with malice", "%s has five letters",
		"%s begins with a vowel", "%s ends with a vowel", "%s is abbreviated", "%s is capitalized", "%s translates as joy",
		"%s sounds like a bell"}
	build := func(premise, conclusion string, dir [2]string) string {
		text := "1. " + dir[0] + " is identical to " + dir[1] + ".\n2. " + premise + ".\n3. Therefore, " + conclusion + ". [1,2]"
		return strings.NewReplacer("{A}", dir[0], "{B}", dir[1]).Replace(text)
	}
	dirs := [][2]string{{"Alice", "Bob"}, {"Bob", "Alice"}}
	refused := func(premise, conclusion string) {
		for _, dir := range dirs {
			text := build(premise, conclusion, dir)
			for _, mode := range []string{"loose", "strict"} {
				src := text
				if mode == "strict" {
					src = "Names: Alice, Bob, Carol\n" + text
				}
				if ok, _ := v483Valid(src, mode); ok {
					t.Errorf("%s substitutes identity into an explicit mention: %q", mode, src)
				}
			}
		}
	}
	// One direction only: "Bob is identical to Alice" hits identity.constant_sides in loose ("bob" is also a verb),
	// which is unrelated to mention.
	valid := func(premise, conclusion string) {
		for _, dir := range dirs[:1] {
			if ok, msg := v483Valid(build(premise, conclusion, dir), "loose"); !ok {
				t.Errorf("loose should apply literal identity in a used position: %q: %s", build(premise, conclusion, dir), msg)
			}
		}
	}
	for _, f := range frames {
		valid("Carol "+strings.Replace(f, "%s", "{A}", 1), "Carol "+strings.Replace(f, "%s", "{B}", 1))
	}
	for _, p := range properties {
		valid(strings.Replace(p, "%s", "{A}", 1), strings.Replace(p, "%s", "{B}", 1))
	}
	valid("Carol's name is {A}", "Carol's name is {B}")
	refused("The name {A} is short", "The name {B} is short")
	for _, noun := range []string{"word", "term", "string", "label", "nickname"} {
		refused("Carol wrote the "+noun+" {A}", "Carol wrote the "+noun+" {B}")
	}
}

// v48.3 (design review, l3 codexA/035): counting quantifiers do not commute with every; loose must not read "exactly one
// student" as a name. Strict refuses the counting word; legacy is the frozen baseline (it refuses the argument on the
// premise's quantifier-order ambiguity).
func TestV483CountingQuantifierExchange(t *testing.T) {
	for _, text := range []string{
		"1. Exactly one student admires every teacher.\n2. Every teacher is such that exactly one student admires that teacher. [1]",
		"1. At most one student admires every teacher.\n2. Every teacher is such that at most one student admires that teacher. [1]",
		"1. At least two students admire every teacher.\n2. Every teacher is such that at least two students admire that teacher. [1]",
		"1. Most students admire every teacher.\n2. Every teacher is such that most students admire that teacher. [1]",
		"1. Few students admire every teacher.\n2. Every teacher is such that few students admire that teacher. [1]",
	} {
		for _, mode := range []string{"loose", "strict", "legacy"} {
			if ok, _ := v483Valid(text, mode); ok {
				t.Errorf("%s certifies a counting-quantifier exchange: %q", mode, text)
			}
		}
	}
	if !strings.Contains(strings.ToLower(EntailmentGateCatalogVersion), "v48") {
		t.Fatal(EntailmentGateCatalogVersion)
	}
}
