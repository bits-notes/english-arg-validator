package validation

import "testing"

func TestV4798WouldBeAttributive(t *testing.T) {
	for _, tc := range []struct {
		s    string
		kind gateConditionalKind
	}{
		{"Bob is a would-be king", materialConditional},
		{"Bob would be a king", wouldConditional},
		{"Bob would be a would-be king", wouldConditional},
	} {
		if got := conditionalKind(tc.s, "Alice is happy"); got != tc.kind {
			t.Errorf("%s: got %v want %v", tc.s, got, tc.kind)
		}
	}
	text := "1. If Alice is happy, then Bob is a would-be king.\n2. It is not the case that Bob is a would-be king.\n3. Therefore, it is not the case that Alice is happy. [1,2]"
	_, r := CheckEntailmentGate(text)
	if !r.Passed {
		t.Fatal(r.Message)
	}
}
