package validation

import (
	"strings"
	"testing"
)

func TestV479ScaffoldPlaceholder(t *testing.T) {
	for _, predicate := range []string{"sleeps in the garden", "sleeps on Monday", "is happy quietly"} {
		text := "1. Every student is such that that student " + predicate + ".\n2. Alice is a student.\n3. Therefore, Alice " + predicate + ". [1,2]"
		_, v := CheckEntailmentGate(text)
		if !v.Passed {
			t.Errorf("%s: %s", predicate, v.Message)
		}
	}
	for depth := 0; depth <= 32; depth++ {
		token := "zzboundindividual" + strings.Repeat("z", depth+1)
		words := ambTokenRE.FindAllString(token, -1)
		if len(words) != 1 || words[0] != token || v477Numeral(token) || termDeterminers[token] || allStrictRules().hasSlotName(token) {
			t.Fatalf("unsafe placeholder %q: %v", token, words)
		}
	}
}
