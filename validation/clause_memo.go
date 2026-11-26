package validation

import "sync"

// Small, bounded caches for immutable lexical results. Keys are exact input
// strings: casing and punctuation are part of the parser contract. Clear on
// saturation so a long-lived process can also benefit from later workloads.
// Oversize statements are computed normally without being retained.
type clauseMemo[V any] struct {
	mu      sync.Mutex
	entries map[string]V
}

func (m *clauseMemo[V]) get(s string, compute func(string) V) V {
	if len(s) > 4096 {
		return compute(s)
	}
	m.mu.Lock()
	v, ok := m.entries[s]
	m.mu.Unlock()
	if ok {
		return v
	}
	v = compute(s)
	m.mu.Lock()
	if m.entries == nil || len(m.entries) >= 8192 {
		m.entries = make(map[string]V)
	}
	m.entries[s] = v
	m.mu.Unlock()
	return v
}

var plainClauseMemo clauseMemo[bool]
var preservingCaseMemo clauseMemo[string]
var groupingSyntaxMemo clauseMemo[string]
