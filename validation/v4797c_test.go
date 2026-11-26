package validation

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestV4797CTemporalScope(t *testing.T) {
	for _, tail := range []string{"before sealing", "after the meeting", "during the night", "until Monday", "since 2020", "of Hamlet", "about Hamlet", "for Carol", "with certainty", "with high probability", "for all we know"} {
		want := tail != "for Carol" && tail != "with certainty" && tail != "with high probability" && tail != "for all we know"
		for _, text := range []string{
			fmt.Sprintf("1. Alice is rich or Bob is poor %s.\n2. It is not the case that Alice is rich.\n3. Bob is poor %s. [1,2]", tail, tail),
			fmt.Sprintf("1. If Alice sleeps, then Bob is poor %s.\n2. It is not the case that Bob is poor %s.\n3. It is not the case that Alice sleeps. [1,2]", tail, tail),
		} {
			_, v := CheckEntailmentGate(text)
			if v.Passed != want {
				t.Errorf("%s: want %v: %s", text, want, v.Message)
			}
		}
	}
}

func TestV4797CWriterFiles(t *testing.T) {
	for _, tc := range []struct {
		path  string
		valid bool
	}{
		{"codex/structure-disjunctive-02", true}, {"neon/structure-disjunctive-02", true},
		{"codex/enthymeme-01", true}, {"neon/canonical-counterexample-02", true},
		{"codex/structure-disjunctive-01", false}, {"neon/structure-disjunctive-01", false},
	} {
		t.Run(tc.path, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(corporaRoot(t), "writer-bench-neon", "out", tc.path, "argument.txt"))
			if os.IsNotExist(err) {
				t.Skip("external writer fixture unavailable")
			}
			if err != nil {
				t.Fatal(err)
			}
			_, v := CheckEntailmentGate(string(raw))
			if v.Passed != tc.valid {
				t.Fatalf("want %v: %s", tc.valid, v.Message)
			}
		})
	}
}
