package validation

import "testing"

func TestV4797ETPlain(t *testing.T) {
	for _, s := range []string{"Bob is home", "it is true that Bob is home", "it is the case that Bob is home", "it is not the case that it is true that Bob is home", "Alice is home or it is true that Bob is home"} {
		if !v4797ETPlain(s, 0) {
			t.Errorf("refused plain clause %s", s)
		}
	}
	for _, s := range []string{"it appears that Bob is home", "it follows that Bob is home", "it is not unlikely that Bob is home", "it is not clear that Bob is home", "it glimmers that Bob is home", "Alice believes that Bob is home", "Alice says that it is true that Bob is home", "Bob might be home", "Bob is probably home", "Alice is home or it is not obvious that Bob is home"} {
		if v4797ETPlain(s, 0) {
			t.Errorf("admitted opaque clause %s", s)
		}
	}
}

func TestV4797ETRoutes(t *testing.T) {
	for _, clause := range []string{"it appears that Bob is home", "it follows that Bob is home", "Alice says that Bob is home", "it is not clear that Bob is home"} {
		for _, text := range []string{
			"1. If Alice is home, then " + clause + ".\n2. It is not the case that " + clause + ".\n3. It is not the case that Alice is home. [1,2]",
			"1. Alice is home or " + clause + ".\n2. It is not the case that " + clause + ".\n3. Alice is home. [1,2]",
			"1. " + clause + " or Alice is home.\n2. It is not the case that " + clause + ".\n3. Alice is home. [1,2]",
		} {
			_, r := CheckEntailmentGate(text)
			if r.Passed {
				t.Errorf("ET admitted: %s", text)
			}
		}
	}
	for _, frame := range []string{"", "it is true that ", "it is the case that "} {
		text := "1. Alice is home or " + frame + "Bob is home.\n2. It is not the case that " + frame + "Bob is home.\n3. Alice is home. [1,2]"
		_, r := CheckEntailmentGate(text)
		if !r.Passed {
			t.Errorf("plain DS: %s", r.Message)
		}
	}
}
