package validation

import "testing"

func TestV4794PassiveClosedList(t *testing.T) {
	p := allStrictRules()
	for _, word := range []string{"pursued", "coveted", "craved", "kicked", "sung", "eaten", "stolen", "written", "known", "shown"} {
		if !p.v4793OpaqueUniversal("Every student was " + word + " by the mayor") {
			t.Errorf("unlisted passive admitted: %s", word)
		}
	}
	for word := range v4794ExtensionalParticiples {
		if p.v4793OpaqueUniversal("Every student was " + word + " by the mayor") {
			t.Errorf("listed passive refused: %s", word)
		}
	}
}
