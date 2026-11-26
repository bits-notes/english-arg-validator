package validation

import "testing"

func TestV4798NaryGroupsAndAdverbs(t *testing.T) {
	p := allStrictRules()
	for _, s := range []string{"Alice sleeps, (Bob dances in the garden), and Carol sleeps", "Alice sleeps and Bob is early", "Alice sleeps and Bob is friendly"} {
		if p.v4798CoordinationRefused(s, true) {
			t.Errorf("refused: %s", s)
		}
	}
	for _, s := range []string{"Alice sleeps and Bob dances fast", "Alice sleeps and Bob dances early", "Alice sleeps and Bob dances very quickly", "Alice sleeps, (Bob sleeps and Carol dances in the garden), and Dave sleeps"} {
		if !p.v4798CoordinationRefused(s, true) {
			t.Errorf("accepted: %s", s)
		}
	}
}
