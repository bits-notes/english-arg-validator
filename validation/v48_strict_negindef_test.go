package validation

import "testing"

// design review s1 ruling (11/24): negation (not / no N) over an unsealed indefinite object is refused in every position.
// The canonical narrow and wide forms, predicate nominals and sealed objects stay VALID.
func TestV48StrictNegatedIndefiniteEverywhere(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"s1/A/054 premise", "Names: Alice\n1. Alice does not chase a mouse.\n2. Therefore, it is not the case that Alice chases a mouse. [1]", false},
		{"s1/A/063 see a doctor", "Names: Alice\n1. Alice does not see a doctor.\n2. Therefore, it is not the case that Alice sees a doctor. [1]", false},
		{"s1/A/009 no-subject", "Names: Alice\n1. No student admires a teacher.\n2. Alice is a student.\n3. Therefore, it is not the case that Alice admires a teacher. [1,2]", false},
		{"s1/B/011 likes", "Names: Alice\n1. No student likes a teacher.\n2. Alice is a student.\n3. Therefore, it is not the case that Alice likes a teacher. [1,2]", false},
		{"s1/B/065 holds a badge", "Names: Alice\n1. No student holds a badge.\n2. Alice is a student.\n3. Therefore, it is not the case that Alice holds a badge. [1,2]", false},
		{"premise reiterated", "Names: Alice\n1. Alice does not chase a mouse.\n2. Therefore, Alice does not chase a mouse. [1]", false},
		{"narrow canonical", "Names: Alice\n1. It is not the case that (Alice chases a mouse).\n2. Therefore, it is not the case that (Alice chases a mouse). [1]", true},
		{"predicate nominal", "Names: Alice\n1. Alice is not a student.\n2. Therefore, Alice is not a student. [1]", true},
		{"no-subject predicate nominal", "Names: Alice\n1. No student is a teacher.\n2. Alice is a student.\n3. Therefore, Alice is not a teacher. [1,2]", true},
		{"definite object ok", "Names: Alice\n1. Alice does not chase the mouse.\n2. Therefore, Alice does not chase the mouse. [1]", true},
		{"sealed object ok", "Names: Alice\n1. No student [admires a teacher].\n2. Alice is a student.\n3. Therefore, it is not the case that Alice [admires a teacher]. [1,2]", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, syn := strictNumberedArgumentResult(tc.text)
			_, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: "strict"})
			if (syn && v.Passed) != tc.valid {
				t.Fatalf("want valid=%v (syntax %v, gate %v): %s", tc.valid, syn, v.Passed, v.Message)
			}
		})
	}
}
