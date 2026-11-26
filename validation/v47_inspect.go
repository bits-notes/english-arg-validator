package validation

// V47Relation is a detached, read-only description of a v17/v22 candidate.
// Candidates are syntactic alternatives, not selected English parses. Term
// slots are ordered; Separators separate slots 1..n (subject is slot 0).
type V47Relation struct {
	Terms                        []V47Term
	Verb                         string
	Separators                   []string
	Order                        []int
	BoundCount                   int
	Scaffold, OuterNot, InnerNot bool
}
type V47Term struct{ Quantifier, Text string }

// V47InspectRelations exposes existing recognizers without changing the gate.
// All slices are copied; callers cannot mutate a recognizer's internal state.
func V47InspectRelations(s string) []V47Relation {
	var out []V47Relation
	for _, r := range relationCandidates(s) {
		v := V47Relation{Verb: r.verb, Separators: append([]string(nil), r.separators...), Order: append([]int(nil), r.order...), BoundCount: r.boundCount, Scaffold: r.scaffold, OuterNot: r.outerNot, InnerNot: r.innerNot}
		for _, t := range r.terms {
			v.Terms = append(v.Terms, V47Term{t.quant, t.text})
		}
		out = append(out, v)
	}
	return out
}

// V47InspectRelative returns the bounded v23 nominal-relative expansion.
func V47InspectRelative(s string) ([]string, bool) { return relativeNP(s, "zzinspectzz") }

// V47InspectScope exposes balanced outer parentheses and the gate's explicit
// Boolean grouping plan. It does not declare an opaque atom unambiguous.
func V47InspectScope(s string) (stripped, op, left, right, why string, managed bool) {
	stripped = folStrip(s)
	op, left, right, managed, why = gateGroupingPlan(stripped)
	return
}

// V47ExplicitFOL reports a successfully parsed explicit variable/literal frame;
// success says nothing about lexical ambiguity inside its atomic operands.
func V47ExplicitFOL(s string) bool {
	if !folExplicit(s) {
		return false
	}
	_, err := parseFOL(s)
	return err == nil
}
