package validation

import (
	"strings"
	"testing"
)

func TestV479Fix3BracketBoundary(t *testing.T) {
	p := allStrictRules()
	for _, marker := range []string{"in which", "with whom"} {
		for _, tc := range []struct {
			body  string
			valid bool
		}{
			{"(it is true that (Bob is rich))", true},
			{"(Bob is rich)", true},
			{"(Bob is rich) in the main", false},
			{"(Bob is rich) (Alice is happy)", false},
			{"(Bob is rich", false},
			{"(Bob is rich))", false},
			{"((Bob is rich)", false},
		} {
			s := "Every case is a situation " + marker + " " + tc.body
			if got := p.v479BarePredicate(s); got != tc.valid {
				t.Errorf("%s: got %v want %v", s, got, tc.valid)
			}
			if tc.valid {
				predicate := "a situation " + marker + " " + tc.body
				report, result := CheckEntailmentGate("1. " + s + ".\n2. The trial is a case.\n3. Therefore, the trial is " + predicate + ". [1,2]")
				// The older quantifier-negation guard independently refuses
				// the with-whom truth wrapper; 5c changes only predicate scope.
				independent := marker == "with whom" && strings.HasPrefix(tc.body, "(it is true")
				if independent {
					if rules := strings.Join(docRules(report), " "); !strings.Contains(rules, "amb.quantifier-negation") || strings.Contains(rules, "amb.every_trailing_modifier") {
						t.Errorf("unexpected independent refusal: %s", rules)
					}
				} else if !result.Passed {
					t.Errorf("%s: %s", marker, result.Message)
				}
			}
		}
	}
}
