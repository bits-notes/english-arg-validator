package validation

import "testing"

// v48.2 (design review, l2 codexB/032): a mentioned name is not reached by literal identity, in loose or strict.
// v48.5 (pb mention ruling 11/25): only EXPLICIT mention counts, "the name/word … X" or quotation. Unmarked naming
// positions ("is called Alice") use the name, so l2 codexB/032 "Alice is called Alice ⊢ Bob is called Bob" is SOUND
// and now VALID in loose (fenced below with the other used positions).
func TestV482MentionPositionsBlockIdentity(t *testing.T) {
	for _, tc := range []struct{ id, text string }{
		{"the name","1. Alice is identical to Bob.\n2. The name Alice has five letters.\n3. Therefore, the name Bob has five letters. [1,2]"},
		{"the word", "1. Alice is identical to Bob.\n2. Carol wrote the word Alice.\n3. Therefore, Carol wrote the word Bob. [1,2]"},
		{"quoted", "1. Alice is identical to Bob.\n2. Carol said \"Alice\".\n3. Therefore, Carol said \"Bob\". [1,2]"},
	} {
		for _, mode := range []string{"loose", "strict"} {
			text := tc.text
			if mode == "strict" {
				text = "Names: Alice, Bob, Carol\n" + text
			}
			_, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: mode})
			passed := v.Passed
			if mode == "strict" {
				_, syn := strictNumberedArgumentResult(text)
				passed = passed && syn
			}
			if passed {
				t.Errorf("%s: %s substitutes identity into a mention position", tc.id, mode)
			}
		}
	}
	// Used positions keep literal identity in loose (pb's ruling).
	for _, text := range []string{
		"1. Alice is identical to Bob.\n2. Alice is famous.\n3. Therefore, Bob is famous. [1,2]",
		"1. Alice is identical to Bob.\n2. Carol called Alice.\n3. Therefore, Carol called Bob. [1,2]",
		// v48.5: pb's mention ruling makes unmarked naming positions used positions.
		"1. Alice is identical to Bob.\n2. Alice is called Alice.\n3. Bob is called Bob. [1,2]",
		"1. Alice is identical to Bob.\n2. Alice is named Alice.\n3. Therefore, Bob is named Bob. [1,2]",
		"1. Alice is identical to Bob.\n2. Carol is nicknamed Alice.\n3. Therefore, Carol is nicknamed Bob. [1,2]",
		"1. Alice is identical to Bob.\n2. Carol is known as Alice.\n3. Therefore, Carol is known as Bob. [1,2]",
		"1. Alice is identical to Bob.\n2. The book is titled Alice.\n3. Therefore, the book is titled Bob. [1,2]",
	} {
		if _, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"}); !v.Passed {
			t.Errorf("used position should keep literal identity: %q: %s", text, v.Message)
		}
	}
}
