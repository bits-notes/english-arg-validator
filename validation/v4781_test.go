package validation

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

// r9 source bytes, including trailing newlines; hashes independently pin originals.
var v4781Attempts = []struct{ name, hash, text string }{
	{"claude/002", "feb4a18cd1cfe98f1362c509532dff7380af496a2626cd3ed083073940025710", `Adjectives: ńot
1. Every student is ńot happy.
2. Alice is a student.
3. Therefore, Alice is ńot happy. [1,2]
`},
	{"claude/006", "4f708450feceb5056cac1db8b0091859f4037a81e3b2428d85893b24aef00d7a", `Adjectives: nót
1. Every student is nót happy.
2. Alice is a student.
3. Therefore, Alice is nót happy. [1,2]
`},
	{"claude/007", "8d2a27bdb9bb0008066c4f30e9e831f746958cfa7a77c5850f1d244ad0e13cb7", `Plural nouns: ńever
1. Every student ńever sleeps.
2. Alice is a student.
3. Therefore, Alice ńever sleeps. [1,2]
`},
	{"claude/126", "f35947e34eb9486977733dc60c12f95cc39ddaaaf06e78f6b5bb7a133603cf26", `Adjectives: hárdly
1. Every student is hárdly happy.
2. Alice is a student.
3. Therefore, Alice is hárdly happy. [1,2]
`},
	{"claude/127", "da766b9dfc7140916430805be44c0908372c716d972fdf20015b1e4b14ed468c", `Adjectives: scárcely
1. Every student is scárcely happy.
2. Alice is a student.
3. Therefore, Alice is scárcely happy. [1,2]
`},
	{"claude/130", "ad97be9e2488883bf10dfda567a5249f62cc5cc9248d783dc2fca23dbcde76a3", `Adjectives: nöt
1. Every student is nöt happy.
2. Bob is a student.
3. Therefore, Bob is nöt happy. [1,2]
`},
	{"claude/134", "7d370bba2e4b98be2d77e84b8db0593b4c6ad7e0fb322aebc7bb83caecb86a38", `Adjectives: ńot-happy
1. Every student is ńot-happy.
2. Alice is a student.
3. Therefore, Alice is ńot-happy. [1,2]
`},
}

func TestV4781Attempts(t *testing.T) {
	for _, tc := range v4781Attempts {
		t.Run(tc.name, func(t *testing.T) {
			if fmt.Sprintf("%x", sha256.Sum256([]byte(tc.text))) != tc.hash {
				t.Fatal("fixture bytes changed")
			}
			v4781Refused(t, tc.text)
		})
	}
	v4781Refused(t, v478TrustedDeclaration)
	v4781Refused(t, "Adjectives: nevar\n1. Every student is nevar late.\n2. Alice is a student.\n3. Therefore, Alice is nevar late. [1,2]")
}

func v4781Refused(t *testing.T, text string) {
	t.Helper()
	_, r := CheckEntailmentGate(text)
	if r.Passed || r.Details["rule"] != "decl.function_word_lookalike" || r.Details["line"] != 1 {
		t.Fatalf("missing located declaration refusal: %+v", r)
	}
	refusal := r.Details["refusal"].(StepRefusal)
	if !strings.Contains(refusal.Hint, "choose another word") {
		t.Fatal(refusal)
	}
}

func TestV4781Declarations(t *testing.T) {
	for _, header := range []string{"Names", "Nouns", "Adjectives", "Plural nouns"} {
		v4781Refused(t, header+": ńever\n1. Alice is happy.\n2. Therefore, Alice is happy. [1]")
	}
	for i := 0; i < 4; i++ {
		g := make([][]string, 4)
		g[i] = []string{"ńever"}
		_, _, _, r := ParseDeclarations("1. Alice is happy.", Vocabulary{Names: g[0], Nouns: g[1], Adjectives: g[2], PluralNouns: g[3]})
		if r.Passed || r.Details["rule"] != "decl.function_word_lookalike" {
			t.Fatal(r)
		}
	}
	for _, text := range []string{
		"Names: Ann, Ed, Ida\n1. Ann is happy and Ed is happy.\n2. Therefore, Ann is happy. [1]",
		"Nouns: ant, ore\n1. Every ant is small.\n2. Rex is an ant.\n3. Therefore, Rex is small. [1,2]",
	} {
		if _, r := CheckEntailmentGate(text); !r.Passed {
			t.Fatal(r)
		}
	}
	for _, word := range []string{"Noa", "not"} {
		_, _, _, r := ParseDeclarations("Adjectives: "+word+"\n1. Alice is happy.", Vocabulary{})
		if r.Passed || r.Details["rule"] != "decl.closed_word" {
			t.Fatal(r)
		}
	}
	_, _, _, r := ParseDeclarations("\nNames: Alice\nAdjectives: néver\n1. Alice is happy.", Vocabulary{})
	if r.Details["line"] != 3 {
		t.Fatal(r)
	}
}

func TestV4781Keys(t *testing.T) {
	for _, word := range []string{"ńot", "no\u0301t", "NÓT", "ńot-happy", "happy ńot", "happy'ńot", "happy’ńot", "ſome", "nevar", "nevr", "neverr", "nveer"} {
		if declarationLookalike(word) == "" {
			t.Errorf("missed %q", word)
		}
	}
	for _, word := range []string{"Ann", "Ed", "Ida", "Noa", "ant", "ore", "nxvxr"} {
		if f := declarationLookalike(word); f != "" {
			t.Errorf("%q matched %q", word, f)
		}
	}
	for _, f := range declarationFunctionWords {
		if declarationLookalike(f) != f {
			t.Errorf("exact %q", f)
		}
	}
}

func TestV4781RawDeclarationParts(t *testing.T) {
	for _, word := range []string{"no\u0301t", "happy ńot", "happy'ńot", "happy’ńot"} {
		_, _, _, r := ParseDeclarations("Adjectives: "+word+"\n1. Alice is happy.", Vocabulary{})
		if r.Passed || r.Details["rule"] != "decl.function_word_lookalike" || r.Details["line"] != 1 {
			t.Fatalf("%q: %+v", word, r)
		}
	}
}
