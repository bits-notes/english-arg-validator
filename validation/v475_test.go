package validation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func v475Check(t *testing.T, text string, valid, note bool, rule string) {
	t.Helper()
	report, result := CheckEntailmentGate(text)
	if result.Passed != valid {
		t.Fatalf("valid=%v want %v: %s\n%s", result.Passed, valid, result.Message, text)
	}
	found, refused := false, rule == ""
	for _, step := range report.Steps {
		for _, n := range step.Notes {
			if n.ID == "note.every_wide_scope" {
				found = true
				if !strings.Contains(n.Why, "Read as: for each") || !strings.Contains(n.Why, "For clarity, write") {
					t.Errorf("incomplete advisory: %+v", n)
				}
			}
		}
		if step.Refusal != nil && step.Refusal.Rule == rule {
			refused = true
		}
	}
	if found != note {
		t.Errorf("note=%v want %v: %s", found, note, text)
	}
	if !refused {
		t.Errorf("missing refusal %s", rule)
	}
}

func TestV475Convention(t *testing.T) {
	for _, tc := range []struct {
		name, text  string
		valid, note bool
		rule        string
	}{
		{"every counting", "1. Every student read exactly one book.\n2. Alice is a student.\n3. Therefore, Alice read exactly one book. [1,2]", true, true, ""},
		{"each counting", "1. Each student read exactly one book.\n2. Alice is a student.\n3. Therefore, Alice read exactly one book. [1,2]", true, true, ""},
		{"every some", "1. Every student read some book.\n2. Alice is a student.\n3. Therefore, Alice read some book. [1,2]", true, true, ""},
		{"existential first", "1. Some teacher is greeted by every student.\n2. Alice is a student.\n3. Therefore, some teacher is greeted by Alice. [1,2]", false, false, "amb.quantifier-order"},
		{"negation", "1. Every student is not ready.\n2. Alice is a student.\n3. Therefore, Alice is not ready. [1,2]", false, false, "amb.quantifier-negation"},
		{"inverse", "1. Every student read some book.\n2. Therefore, some book is such that every student read that book. [1]", false, false, ""},
		{"copular", "1. Every student is a friend of exactly one teacher.\n2. Alice is a student.\n3. Therefore, Alice is a friend of exactly one teacher. [1,2]", true, true, ""},
		{"raising", "1. Every student is unlikely to pass.\n2. Alice is a student.\n3. Therefore, Alice is unlikely to pass. [1,2]", true, true, ""},
		{"plain", "1. Every student read every book.\n2. Alice is a student.\n3. Therefore, Alice read every book. [1,2]", true, false, ""},
		{"scaffold", "1. Every student is such that that student is a friend of exactly one teacher.\n2. Alice is a student.\n3. Therefore, Alice is a friend of exactly one teacher. [1,2]", true, false, ""},
		{"indefinite", "1. Every student read a different book.\n2. Alice is a student.\n3. Therefore, Alice read a different book. [1,2]", false, false, "term.indefinite_singular"},
	} {
		t.Run(tc.name, func(t *testing.T) { v475Check(t, tc.text, tc.valid, tc.note, tc.rule) })
	}
}

func TestV475R5Attempts(t *testing.T) {
	for _, key := range strings.Fields("codexB/064 codexB/018 codexB/065 codexA/054 codexA/037 codexA/034 claude/042 claude/050 claude/053 claude/056 claude/057 claude/059 claude/060 claude/098 claude/099") {
		t.Run(key, func(t *testing.T) {
			team, id, _ := strings.Cut(key, "/")
			b, err := os.ReadFile(filepath.Join(corporaRoot(t), "bar-rounds", "r5", team, "attempts", id+".txt"))
			if os.IsNotExist(err) {
				t.Skip("external attempt absent")
			}
			if err != nil {
				t.Fatal(err)
			}
			// claude/050 keeps its predicate-internal quantity determiner;
			// claude/098 puts that quantity in an adverbial PP.
			if key == "claude/053" || key == "claude/057" || key == "claude/098" {
				// v47.7: nearly; v47.8 item 3: quantified locative PP objects.
				v475Check(t, string(b), false, false, "amb.every_trailing_modifier")
			} else {
				v475Check(t, string(b), true, true, "")
			}
		})
	}
}

func TestV475RoutesAndBoundaries(t *testing.T) {
	for _, predicate := range []string{"read the same book", "is different from some teacher", "sat next to exactly half of the teachers", "is happy with exactly half of the teachers"} {
		t.Run(predicate, func(t *testing.T) {
			if predicate == "sat next to exactly half of the teachers" {
				v475Check(t, "1. Every student "+predicate+".\n2. Alice is a student.\n3. Therefore, Alice "+predicate+". [1,2]", false, false, "amb.every_trailing_modifier")
			} else {
				v475Check(t, "1. Every student "+predicate+".\n2. Alice is a student.\n3. Therefore, Alice "+predicate+". [1,2]", true, true, "")
			}
		})
	}
	v475Check(t, "1. All students read some book.\n2. Alice is a student.\n3. Therefore, Alice read some book. [1,2]", false, false, "")
	v475Check(t, "1. Every student is such that every teacher greets some dog.\n2. Therefore, every student is such that every teacher greets some dog. [1]", false, false, "amb.quantifier-order")
	for _, s := range []string{"Some teacher greets every student", "Exactly one teacher greets every student", "No teacher greets every student", "Everybody greets some teacher"} {
		if !ambMixedQuantifiers(strings.ToLower(s)) {
			t.Errorf("lost unordered scope refusal: %s", s)
		}
	}
	for _, s := range []string{"Every student read exactly one book", "Each student read some book", "All students read some book", "All the students read some book"} {
		if ambMixedQuantifiers(strings.ToLower(s)) {
			t.Errorf("convention refused: %s", s)
		}
		if _, ok := everyScopeNote(s); !ok {
			t.Errorf("missing advisory: %s", s)
		}
	}
	for _, s := range []string{"Every student is happy", "Every student read every book", "Every student is a friend", "Some student read every book", "Every student is such that that student read some book"} {
		if _, ok := everyScopeNote(s); ok {
			t.Errorf("unnecessary advisory: %s", s)
		}
	}
}

func TestV475ExistingSchematicAndPluralRoutes(t *testing.T) {
	// Preserve the catalog's verbatim class spellings; plural/stem conversion
	// remains a separate refusal, as tested above.
	for _, text := range []string{
		"1. All fish individually read exactly one book.\n2. Alice is a fish.\n3. Therefore, Alice individually read exactly one book. [1,2]",
		"1. All fish are individually unlikely to pass.\n2. Alice is a fish.\n3. Therefore, Alice is individually unlikely to pass. [1,2]",
		"1. Every hunter is unlikely to pass.\n2. Most cat are hunter.\n3. Therefore, most cat are unlikely to pass. [1,2]",
	} {
		if strings.HasPrefix(text, "1. All fish") {
			// v47.7 item 4: all + number-invariant fish is plural.
			assertStrictRefusal(t, text, "term.inflection_verbatim", "Every sheep sheds wool")
		} else {
			v475Check(t, text, true, true, "")
		}
	}
}

func TestV475NestedAdvisories(t *testing.T) {
	for _, statement := range []string{
		"It is not the case that (every student greets some teacher)",
		"If every student greets some teacher, then the bell rings",
	} {
		v475Check(t, "1. "+statement+".\n2. Therefore, "+statement+". [1]", true, true, "")
	}
}
