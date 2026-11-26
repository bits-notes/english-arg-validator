package validation

import "testing"

func TestV4797BConditionalPlaces(t *testing.T) {
	for _, tc := range []struct {
		clause, header string
		valid          bool
	}{
		{"Bob is a duke in Hamlet", "", false},
		{"Bob is a duke on paper", "", false},
		{"Bob is a duke in France", "", false},
		{"Bob sleeps in the garden", "", true},
		{"Bob sleeps in Paris", "", true},
		{"Bob is a duke in the room", "", true},
		{"Bob sleeps in Avonlea", "Places: Avonlea\n", true},
		{"Bob sleeps in Avonlea", "Names: Avonlea\n", false},
	} {
		for _, antecedent := range []bool{false, true} {
			left, right := "Alice is a king", tc.clause
			if antecedent {
				left, right = right, left
			}
			text := tc.header + "1. If " + left + ", then " + right + ".\n2. It is not the case that " + right + ".\n3. It is not the case that " + left + ". [1,2]"
			t.Run(text, func(t *testing.T) {
				_, v := CheckEntailmentGate(text)
				if v.Passed != tc.valid {
					t.Fatalf("want %v: %s", tc.valid, v.Message)
				}
			})
		}
	}
}
