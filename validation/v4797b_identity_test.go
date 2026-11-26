package validation

import "testing"

func TestV4797BIdentityReputation(t *testing.T) {
	for _, predicate := range []string{"an authority", "an expert", "a figure", "a personality", "a big name"} {
		t.Run(predicate, func(t *testing.T) {
			text := "1. Alice is identical to Bob.\n2. Alice is " + predicate + ".\n3. Therefore, Bob is " + predicate + ". [1,2]"
			r, v := CheckEntailmentGate(text)
			if v.Passed {
				t.Fatalf("reputation transported: %s / %v", text, docRules(r))
			}
			if !v4793IntensionalRE.MatchString(predicate) {
				t.Fatal("missing shared tag")
			}
		})
	}
	if v4793IntensionalRE.MatchString("a character in the play") {
		t.Fatal("character must remain untagged")
	}
}
