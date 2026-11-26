package validation

import "testing"

func TestV4797CPrenominalFrames(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"restrictor", "1. Every Hamlet ghost is a king.\n2. Alice is a Hamlet ghost.\n3. Therefore, Alice is a king. [1,2]", false},
		{"predicate", "1. Every ghost is a Hamlet king.\n2. Alice is a ghost.\n3. Therefore, Alice is a Hamlet king. [1,2]", false},
		{"relational", "1. Every ghost of Hamlet is a king.\n2. Alice is a ghost of Hamlet.\n3. Therefore, Alice is a king. [1,2]", true},
		{"gazetteer", "1. Every Paris cafe is busy.\n2. The corner cafe is a Paris cafe.\n3. Therefore, the corner cafe is busy. [1,2]", true},
		{"declared", "Places: Hamlet\n1. Every Hamlet ghost is a king.\n2. Alice is a Hamlet ghost.\n3. Therefore, Alice is a king. [1,2]", true},
		// r14 claude/143: a "no" restrictor drops the fiction frame like "every"; the locative control stays VALID.
		{"no_fiction", "1. No ghost in Hamlet is alive.\n2. Alice is a ghost in Hamlet.\n3. Therefore, it is not the case that Alice is alive. [1,2]", false},
		{"no_locative", "1. No ghost in the room is alive.\n2. Alice is a ghost in the room.\n3. Therefore, it is not the case that Alice is alive. [1,2]", true},
		// Sweep regressions: a preposition-like adjective with no object is not a PP; weather "it" is a plain clause.
		// v47.9.9: Half is a quantified first subject and requires grouping.
		{"round_no_object", "1. Half is red.\n2. Half is round.\n3. Therefore, Half is red and Half is round. [1,2]", false},
		{"weather_dilemma", "1. If it rains, then the road is wet.\n2. If it snows, then the road is icy.\n3. Either it is not the case that the road is wet or it is not the case that the road is icy.\n4. Therefore, either it is not the case that it rains or it is not the case that it snows. [1,2,3]", true},
		{"weather_frame_mt", "1. If it rains, then it is likely that the road is wet.\n2. It is not the case that it is likely that the road is wet.\n3. Therefore, it is not the case that it rains. [1,2]", false},
		// Regression (writer bench neon/enthymeme-01): a later clause's subject + modal is not a prenominal frame.
		{"modal_after_then", "1. If X is a surface, then X will be slippery tomorrow.\n2. Therefore, if X is a surface, then X will be slippery tomorrow. [1]", true},
		{"name_will", "1. If Bob is a surface, then Carol will be slippery.\n2. Therefore, if Bob is a surface, then Carol will be slippery. [1]", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, v := CheckEntailmentGate(tc.text)
			if v.Passed != tc.valid {
				t.Fatalf("want %v: %s / %v", tc.valid, v.Message, docRules(r))
			}
		})
	}
}

func TestV4797CMultiwordPlaceModifiers(t *testing.T) {
	p := allStrictRules()
	p.vocabulary = &Vocabulary{Places: []string{"New Avonlea"}}
	for _, s := range []string{"Every New York cafe is busy", "Every Los Angeles cafe is busy", "Every New Avonlea cafe is busy", "Alice is a New Avonlea student"} {
		if p.v4797PrenominalFrame(s) {
			t.Errorf("declared/gazetteer name refused: %s", s)
		}
	}
	if !p.v4797PrenominalFrame("Every Middle Earth ghost is a king") {
		t.Fatal("non-place compound admitted")
	}
}
