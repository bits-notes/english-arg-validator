package validation

import "testing"

func TestV4797BCopularPlaces(t *testing.T) {
	for _, place := range []string{"the country", "France", "Paris", "the city", "the old town", "the village", "the district", "the province", "the nation", "the state", "the county", "the school", "the hospital", "the company", "the team"} {
		for _, pred := range []string{"is innocent", "is guilty", "is legal", "is a voter", "is rich"} {
			t.Run(pred+" in "+place, func(t *testing.T) {
				text := "1. Every student is such that that student " + pred + " in " + place + ".\n2. Alice is a student.\n3. Alice " + pred + " in " + place + ". [1,2]"
				_, v := CheckEntailmentGate(text)
				if v.Passed {
					t.Fatal("admitted jurisdiction: " + text)
				}
			})
		}
	}
	for _, pred := range []string{"sleeps in Paris", "lives in France", "sleeps in the city", "is happy in the garden", "is a student in the room", "is happy near the river", "is happy in the Nile", "sleeps in the school"} {
		t.Run(pred, func(t *testing.T) {
			text := "1. Every student is such that that student " + pred + ".\n2. Alice is a student.\n3. Alice " + pred + ". [1,2]"
			_, v := CheckEntailmentGate(text)
			if !v.Passed {
				t.Fatal(v.Message)
			}
		})
	}
}
