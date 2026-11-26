package validation

import "testing"

func TestV4797BNamePlaceCollision(t *testing.T) {
	for _, pair := range [][2]string{{"Avonlea", "Avonlea"}, {"AVONLEA", "Avonlea"}, {"Zoë", "Zoe"}, {"Straße", "Strasse"}} {
		for _, reverse := range []bool{false, true} {
			a, b := pair[0], pair[1]
			if reverse {
				a, b = b, a
			}
			for _, tc := range []struct {
				header string
				extra  Vocabulary
			}{
				{"Names: " + a + "\nPlaces: " + b, Vocabulary{}},
				{"Places: " + b + "\nNames: " + a, Vocabulary{}},
				{"Names: " + a, Vocabulary{Places: []string{b}}},
				{"Places: " + b, Vocabulary{Names: []string{a}}},
				{"", Vocabulary{Names: []string{a}, Places: []string{b}}},
			} {
				_, _, _, v := ParseDeclarations(tc.header+"\n1. Alice sleeps.", tc.extra)
				if v.Passed {
					t.Fatalf("accepted overlap: %s %+v", tc.header, tc.extra)
				}
			}
		}
	}
	for _, tc := range []struct {
		header string
		extra  Vocabulary
	}{
		{"Places: Avonlea", Vocabulary{Places: []string{"Avonlea"}}},
		{"Names: Alice", Vocabulary{Names: []string{"Alice"}}},
		{"Names: Alice\nPlaces: Avonlea", Vocabulary{}},
	} {
		_, _, _, v := ParseDeclarations(tc.header+"\n1. Alice sleeps.", tc.extra)
		if !v.Passed {
			t.Fatal(v.Message)
		}
	}
}
