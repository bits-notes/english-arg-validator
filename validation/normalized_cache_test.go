package validation

import (
	"fmt"
	"sync"
	"testing"
)

// Exercise the admission boundary without normalizing 50,000 filler clauses.
// These tests are sequential; restore the previous cache for later tests.
func saturateNormalizedCache(t *testing.T) {
	t.Helper()
	saved := make(map[any]any)
	normalizedClauseCache.Range(func(k, v any) bool { saved[k] = v; return true })
	savedCount := normalizedClauseCount.Load()
	t.Cleanup(func() {
		normalizedClauseCache.Clear()
		for k, v := range saved {
			normalizedClauseCache.Store(k, v)
		}
		normalizedClauseCount.Store(savedCount)
	})
	normalizedClauseCache.Clear()
	for i := 0; i < normalizedClauseCacheLimit; i++ {
		s := fmt.Sprintf("cache filler %d", i)
		normalizedClauseCache.Store(s, s)
	}
	normalizedClauseCount.Store(normalizedClauseCacheLimit)
}

func TestNormalizedCacheAdmitsAfterSaturation(t *testing.T) {
	saturateNormalizedCache(t)
	for _, s := range []string{
		"  Ada isn't ready. ", "If Ann sings, then Bob dances.",
		"(Both Ann sings and Bob dances)", "Every thing is red.", "",
	} {
		want := normalizeClauseUncached(s)
		for i := 0; i < 2; i++ {
			if got := normalizeClause(s); got != want {
				t.Fatalf("normalization changed for %q: %q != %q", s, got, want)
			}
		}
		if got, ok := normalizedClauseCache.Load(s); !ok || got != want {
			t.Fatalf("cache stopped admitting new clauses after saturation: %q", s)
		}
	}
}

func TestNormalizedCacheConcurrentSaturation(t *testing.T) {
	saturateNormalizedCache(t)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 64; j++ {
				// Include shared misses as well as unique misses during rollover.
				for _, s := range []string{"  Ann isn't ready. ", fmt.Sprintf("Clause %d %d.", i, j)} {
					if got, want := normalizeClause(s), normalizeClauseUncached(s); got != want {
						t.Errorf("normalization changed for %q: %q != %q", s, got, want)
					}
				}
			}
		}(i)
	}
	wg.Wait()
	n := int64(0)
	normalizedClauseCache.Range(func(_, _ any) bool { n++; return true })
	if n > normalizedClauseCacheLimit || n != normalizedClauseCount.Load() {
		t.Fatalf("cache bound/accounting: entries=%d counter=%d", n, normalizedClauseCount.Load())
	}
	if _, ok := normalizedClauseCache.Load("  Ann isn't ready. "); !ok {
		t.Fatal("concurrent rollover did not admit later clauses")
	}
}
