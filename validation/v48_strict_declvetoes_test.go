package validation

import "testing"

// Strict keeps the legacy declaration soundness vetoes (design review 11/24): quantity, collective and quantifier
// declarations reopen the r2–r5 holes, and case-variant names collide (r14/codexB/053). Sealed predicates still work.
func TestV48StrictDeclarationVetoes(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"dozen", "Nouns: dozen\n1. Every package is heavy.\n2. The dozen is a package.\n3. Therefore, the dozen is heavy. [1,2]", false},
		{"cattle", "Nouns: cattle\n1. Every animal is hungry.\n2. The cattle is an animal.\n3. Therefore, the cattle is hungry. [1,2]", false},
		{"someone", "Names: Someone\n1. If X sings, then X dances.\n2. Someone sings.\n3. Therefore, Someone dances. [1,2]", false},
		{"case collision", "Names: Alice, ALICE\n1. Alice is happy.\n2. ALICE is happy. [1]", false},
		{"name collides with lowercase noun", "Names: Rose\n1. Rose is red.\n2. Therefore, rose is red. [1]", false},
		{"identity into a household word", "Names: Rose, Lily\n1. Rose is identical to Lily.\n2. Rose is a household word.\n3. Therefore, Lily is a household word. [1,2]", true}, // v48.1 pb literal-identity ruling
		{"identity into a celebrity", "Names: Rose, Lily\n1. Rose is identical to Lily.\n2. Rose is a celebrity.\n3. Therefore, Lily is a celebrity. [1,2]", true}, // v48.1 pb literal-identity ruling
		{"identity into a character", "Names: Carol, Alice\n1. Carol is identical to Alice.\n2. Carol is a character.\n3. Therefore, Alice is a character. [1,2]", true}, // v48.1 pb literal-identity ruling
		{"identity into admires (explicit notation)", "1. alice is identical to blair.\n2. every x is such that (x admires alice).\n3. Therefore, every x is such that (x admires blair). [1,2]", true}, // v48.1 pb literal-identity ruling
		{"identity into greets (extensional)", "1. alice is identical to blair.\n2. every x is such that (x greets alice).\n3. Therefore, every x is such that (x greets blair). [1,2]", true},
		{"plain identity ok", "Names: Rose, Lily\n1. Rose is identical to Lily.\n2. Rose is tall.\n3. Therefore, Lily is tall. [1,2]", true},
		{"homograph noun refused","Nouns: reservoir\n1. The reservoir is wet.\n2. Therefore, the reservoir is wet. [1]", false},
		{"homograph name ok", "Names: Bob\n1. Bob is happy.\n2. Therefore, Bob is happy. [1]", true},
		{"declared noun ok","Nouns: aqueduct\n1. If the aqueduct is wet, then the town is safe.\n2. The aqueduct is wet.\n3. Therefore, the town is safe. [1,2]", true},
		{"seal ok", "Names: Imani\n1. Every badge holder [is permitted to enter the archive].\n2. If X holds a badge, then X is a badge holder.\n3. Imani holds a badge.\n4. Therefore, Imani is a badge holder. [2,3]\n5. Therefore, Imani [is permitted to enter the archive]. [1,4]", true},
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

func strictNumberedArgumentResult(text string) (NumberedArgument, bool) {
	a, _, r := strictNumberedArgument(text, EntailmentGateOptions{Mode: "strict"})
	return a, r.Passed
}
