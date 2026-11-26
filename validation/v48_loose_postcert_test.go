package validation

import "testing"

// design review post-certificate ruling (2026-11-24) for loose mode.
func TestV48LoosePostCertRuling(t *testing.T) {
	for _, tc := range []struct {
		name  string
		rule  string
		texts []string
		warn  bool
	}{
		{"amb default warns", "amb.scaffold_trailing_hedge", nil, true},
		{"amb unlisted default warns", "amb.some_future_family", nil, true},
		{"grouping warns", "cond.coordination_grouping", nil, true},
		{"opaque stays refused", "term.opaque_property", nil, false},
		{"prenominal frame stays refused", "amb.prenominal_frame", nil, false},
		{"MT future-only warns", "cond.modus_tollens", []string{"if alice is home, then bob will be home", "it is not the case that bob will be home"}, true},
		{"MT contracted future warns", "cond.modus_tollens", []string{"if alice is home, then bob'll be home"}, true},
		{"MT epistemic refuses", "cond.modus_tollens", []string{"if alice is home, then bob is likely home"}, false},
		{"MT future plus epistemic refuses", "cond.modus_tollens", []string{"if alice is home, then bob will probably be home", "it appears that bob will be home"}, false},
		{"DS has-to refuses", "cond.disjunctive_syllogism", []string{"either (bob has to leave) or (carol sings)"}, false},
		{"DS tends-to refuses", "cond.disjunctive_syllogism", []string{"either (bob tends to leave) or (carol sings)"}, false},
		{"MT with no trigger at all refuses", "cond.modus_tollens", []string{"if alice is home, then bob is home"}, false},
		{"modus ponens refuses", "cond.modus_ponens", []string{"if alice is home, then bob will be home"}, false},
		{"other cond default refuses", "cond.hypothetical_syllogism", nil, false},
		{"scope default warns", "scope.new_family", nil, true},
		{"term default refuses", "term.new_family", nil, false},
	} {
		got := loosePostCertWarns(&StepRefusal{Rule: tc.rule, RuleSource: "conditional"}, tc.texts)
		if got != tc.warn {
			t.Errorf("%s: loosePostCertWarns(%s) = %v, want %v", tc.name, tc.rule, got, tc.warn)
		}
	}
}
