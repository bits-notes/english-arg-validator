package lexicon

import (
	"embed"
	"strings"
)

//go:embed verbs_strict.txt
var strictVerbFiles embed.FS

// StrictVerbForms keeps strict-only finite past and participle spellings.
type StrictVerbForms struct {
	Base, Singular   string
	Past, Participle []string
}

var strictVerbs, strictVerbSpellings = func() (map[string]StrictVerbForms, map[string]bool) {
	data, _ := strictVerbFiles.ReadFile("verbs_strict.txt")
	forms := map[string]StrictVerbForms{}
	spellings := map[string]bool{}
	for _, row := range strings.Split(string(data), "\n") {
		w := strings.Fields(row)
		if len(w) != 4 || strings.HasPrefix(row, "#") {
			continue
		}
		f := StrictVerbForms{w[0], w[1], strings.Split(w[2], ","), strings.Split(w[3], ",")}
		forms[f.Base] = f
		spellings[f.Base] = true
		spellings[f.Singular] = true
		for _, p := range append(append([]string{}, f.Past...), f.Participle...) {
			spellings[p] = true
		}
	}
	return forms, spellings
}()

func IsStrictVerb(word string) bool { return strictVerbSpellings[word] }
func LookupStrictVerbForms(base string) (StrictVerbForms, bool) {
	f, ok := strictVerbs[base]
	return f, ok
}

// StrictVerbInflection checks finite or negative base positions without stemming guesses.
func StrictVerbInflection(word string, base bool) (string, bool) {
	if base {
		f, ok := strictVerbs[word]
		return f.Singular, ok
	}
	for _, f := range strictVerbs {
		if word == f.Singular {
			return word, true
		}
		for _, p := range f.Past {
			if word == p {
				return word, true
			}
		}
	}
	return "", false
}
