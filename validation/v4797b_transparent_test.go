package validation

import "testing"

func TestV4797BTransparentBoth(t *testing.T) {
	for _, s := range []string{
		"it is the case both that Alice sleeps, and that Bob sleeps",
		"it is not the case that it is the case both that Alice sleeps, and that Bob sleeps",
		"it is the case both that (it is the case both that Alice sleeps, and that Bob sleeps), and that Carol sleeps",
	} {
		if !v4797ETPlain(s, 0) {
			t.Errorf("refused transparent conjunction: %s", s)
		}
	}
	for _, s := range []string{
		"it is the case both that Alice sleeps, and that Bob might sleep",
		"it is the case both that Alice believes that Bob sleeps, and that Carol sleeps",
		"it is the case both that Alice sleeps, and that it appears that Bob sleeps",
		"it is the case both that Alice sleeps",
		"it is the case both that Alice sleeps, and that",
		"it is probably the case both that Alice sleeps, and that Bob sleeps",
		"it is not the case that it is the case both that Alice sleeps, and that Bob is a duke in Hamlet",
	} {
		if v4797ETPlain(s, 0) {
			t.Errorf("admitted nonplain conjunction: %s", s)
		}
	}
}
