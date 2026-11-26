package validation

import (
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"strings"
)

// Comparisons inherit review only from an extensional reviewed adjective.
func v4793ReviewedComparison(word string) bool {
	reviewed := func(base string) bool { return lex.IsAdjective(base) && !v4793IntensionalWords[base] }
	switch word {
	case "better", "best":
		return reviewed("good")
	case "worse", "worst":
		return reviewed("bad")
	}
	for _, suffix := range []string{"er", "est"} {
		if !strings.HasSuffix(word, suffix) {
			continue
		}
		stem := strings.TrimSuffix(word, suffix)
		if reviewed(stem) || reviewed(stem+"e") {
			return true
		}
		if strings.HasSuffix(stem, "i") && reviewed(strings.TrimSuffix(stem, "i")+"y") {
			return true
		}
		r := []rune(stem)
		if len(r) >= 2 && r[len(r)-1] == r[len(r)-2] && strings.ContainsRune("bcdfghjklmnpqrstvwxyz", r[len(r)-1]) && reviewed(string(r[:len(r)-1])) {
			return true
		}
	}
	return false
}
