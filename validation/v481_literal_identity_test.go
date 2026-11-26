package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The 40 identity rows moved out of the strict hole fixture: strict either certifies them (6, also in the SOUND
// fixture) or refuses them for a grammar reason only, never an identity rule.
func TestV481LiteralIdentityRows(t *testing.T) {
	data, err := os.ReadFile("testdata/v481_literal_identity_rows.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		ID, Text    string
		StrictValid bool `json:"strict_valid"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 40 {
		t.Fatalf("want 40 rows, got %d", len(rows))
	}
	for _, row := range rows {
		_, syn := strictNumberedArgumentResult(row.Text)
		_, v := CheckEntailmentGate(row.Text, EntailmentGateOptions{Mode: "strict"})
		if (syn && v.Passed) != row.StrictValid {
			t.Errorf("%s: strict valid=%v, want %v: %s", row.ID, syn && v.Passed, row.StrictValid, v.Message)
		}
		if strings.Contains(v.Message, "opaque_identity") || strings.Contains(v.Message, "identity.") {
			t.Errorf("%s: refused by an identity rule: %s", row.ID, v.Message)
		}
	}
}

// pb literal-identity ruling (2026-11-24, relayed verbatim by design review): "I think this is a case where the literal
// validity of the argument is correct, and we should allow all three. The fact that weird conclusions seem to be drawn
// is an indication that the statements are not precise enough to be useful, not that the arguments are invalid".
// Identity substitution reaches ANY predicate in strict and loose. Seals stay verbatim; UI into an intensional passive
// is quantifier scope, not identity, and stays refused. Legacy is the frozen v47.9.10 baseline and is not changed.
func TestV481LiteralIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, mode, text string
		valid            bool
	}{
		{"strict tier 2 beloved", "strict", "Names: Alice, Bob\n1. Alice is identical to Bob.\n2. Alice is beloved.\n3. Therefore, Bob is beloved. [1,2]", true},
		{"strict tier 2 idol", "strict", "Names: Alice, Bob\n1. Alice is identical to Bob.\n2. Alice is an idol.\n3. Therefore, Bob is an idol. [1,2]", true},
		{"strict tier 2 famous", "strict", "Names: Alice, Bob\n1. Alice is identical to Bob.\n2. Alice is famous.\n3. Therefore, Bob is famous. [1,2]", true},
		{"strict tier 3 character", "strict", "Names: Carol, Alice\n1. Carol is identical to Alice.\n2. Carol is a character.\n3. Therefore, Alice is a character. [1,2]", true},
		{"strict tier 3 hero", "strict", "Names: Alice, Bob\n1. Alice is identical to Bob.\n2. Alice is a hero.\n3. Therefore, Bob is a hero. [1,2]", true},
		{"strict word-about-name", "strict", "Names: Rose, Lily\n1. Rose is identical to Lily.\n2. Rose is a household word.\n3. Therefore, Lily is a household word. [1,2]", true},
		{"strict relational admires", "strict", "1. alice is identical to blair.\n2. every x is such that (x admires alice).\n3. Therefore, every x is such that (x admires blair). [1,2]", true},
		{"strict seal stays verbatim", "strict", "Names: Alice, Bob\n1. Alice is identical to Bob.\n2. Alice [is believed to be a spy].\n3. Therefore, Bob [is believed to be a spy]. [1,2]", false},
		{"loose tier 1 believed", "loose", "1. Alice is identical to Bob.\n2. Alice is believed to be a spy.\n3. Therefore, Bob is believed to be a spy. [1,2]", true},
		{"loose tier 2 famous", "loose", "1. Alice is identical to Bob.\n2. Alice is famous.\n3. Therefore, Bob is famous. [1,2]", true},
		{"loose tier 3 villain", "loose", "1. Alice is identical to Bob.\n2. Alice is a villain.\n3. Therefore, Bob is a villain. [1,2]", true},
		{"loose attitude complement", "loose", "1. Lois believes that Superman flies.\n2. Superman is identical to Clark.\n3. Therefore, Lois believes that Clark flies. [1,2]", true},
		{"loose object position", "loose", "1. Alice is identical to Bob.\n2. Carol admires Alice.\n3. Therefore, Carol admires Bob. [1,2]", true},
		{"loose UI into intensional passive stays refused", "loose", "1. Every student was sought.\n2. Alice is a student.\n3. Therefore, Alice was sought. [1,2]", false},
		{"strict UI into intensional passive stays refused", "strict", "Names: Alice\n1. Every student was sought.\n2. Alice is a student.\n3. Therefore, Alice was sought. [1,2]", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: tc.mode})
			passed := v.Passed
			if tc.mode == "strict" {
				_, syn := strictNumberedArgumentResult(tc.text)
				passed = passed && syn
			}
			if passed != tc.valid {
				t.Fatalf("want valid=%v: %s", tc.valid, v.Message)
			}
		})
	}
}
