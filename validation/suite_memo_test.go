package validation

import (
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestStrictMemoParity(t *testing.T) {
	texts := []string{
		"Every sailor admires some pilot",
		"Ada gave a book to Bob",
		"The hole-related models differ from one another only within the hole by diffeomorphic mathematical description",
		"some cats",
		"three",
		"Ada",
		"every x is such that x admires x",
	}
	memo := strictMemo{}
	for _, base := range []strictRules{allStrictRules(), allStrictRules().without("slot.value_singular"), allStrictRules().without("term.indefinite_singular"), allStrictRules().without("term.numeral")} {
		for _, text := range texts {
			for _, fn := range []struct {
				name string
				call func(strictRules, string) any
			}{
				{"relation", func(p strictRules, s string) any { return p.relationCandidates(s) }},
				{"nplace", func(p strictRules, s string) any { return p.nplaceCandidates(s) }},
				{"term", func(p strictRules, s string) any { return p.admissibleInstanceTerm(s) }},
			} {
				uncached := base
				uncached.fired = &firedRules{ids: map[string]bool{}}
				want := fn.call(uncached, text)
				// Separate recorders for cold and warm calls, sharing only the memo.
				for i := 0; i < 2; i++ {
					cached := base
					cached.memo = &memo
					cached.fired = &firedRules{ids: map[string]bool{}}
					got := fn.call(cached, text)
					if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(cached.fired, uncached.fired) {
						t.Fatalf("%s %q warm=%v: result or refusal hits changed", fn.name, text, i == 1)
					}
				}
			}
		}
	}
}

func TestClauseMemoParity(t *testing.T) {
	var memo clauseMemo[string]
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, text := range []string{"Ada isn't ready.", "If P, then Q", "(Both A and B)", "", strings.Repeat("x", 4097)} {
				for j := 0; j < 2; j++ {
					if got, want := memo.get(text, normalizeClausePreservingCaseUncached), normalizeClausePreservingCaseUncached(text); got != want {
						t.Errorf("normalization changed for %q", text)
					}
					if v13PlainClause(text) != v13PlainClauseUncached(text) {
						t.Errorf("plain clause changed for %q", text)
					}
					if groupingSyntax(text) != groupingSyntaxUncached(text) {
						t.Errorf("grouping syntax changed for %q", text)
					}
				}
			}
		}()
	}
	wg.Wait()
	if _, ok := memo.entries[strings.Repeat("x", 4097)]; ok {
		t.Fatal("oversize key retained")
	}
}

// Compare every output field, including forms and recorded refusal hits.
func TestStrictMemoReportParity(t *testing.T) {
	for _, text := range []string{
		"1. Every sailor admires some pilot.\n2. Therefore, some pilot is admired by every sailor. [1]",
		"1. Ada gave a book to Bob.\n2. Therefore, Ada gave a book to Bob. [1]",
		"1. If Ann sings, then Bob dances.\n2. Ann sings.\n3. Therefore, Bob dances. [1,2]",
		"1. Three is red.\n2. Therefore, something is red. [1]",
	} {
		uncached := allStrictRules()
		uncached.memo = new(strictMemo) // a nil map explicitly bypasses memoization
		wantReport, wantResult := uncached.CheckEntailmentGate(text)
		gotReport, gotResult := allStrictRules().CheckEntailmentGate(text)
		if !reflect.DeepEqual(gotReport, wantReport) || !reflect.DeepEqual(gotResult, wantResult) {
			t.Fatalf("report/result changed under memoization: %s", text)
		}
	}
}
