package validation

// A memo belongs to a single step evaluation and its diagnostic retries. The
// complete policy (including local name evidence) remains in the key. Recorders
// are excluded from the key, but their hits are captured and replayed so a warm
// lookup has exactly the same diagnostic effects as a fresh computation.
type strictMemoKey struct {
	policy strictRules
	kind   string
	text   string
}

type strictMemoEntry struct {
	value any
	hits  []string
}

type strictMemo map[strictMemoKey]strictMemoEntry

func memoStrict[V any](policy strictRules, kind, text string, compute func(strictRules, string) V) V {
	if policy.memo == nil || *policy.memo == nil || len(text) > 4096 {
		return compute(policy, text)
	}
	keyPolicy := policy
	keyPolicy.memo, keyPolicy.fired = nil, nil
	key := strictMemoKey{keyPolicy, kind, text}
	if entry, ok := (*policy.memo)[key]; ok {
		for _, id := range entry.hits {
			policy.hit(id)
		}
		return entry.value.(V)
	}
	local := policy
	local.fired = &firedRules{ids: map[string]bool{}}
	value := compute(local, text)
	entry := strictMemoEntry{value: value}
	for id := range local.fired.ids {
		entry.hits = append(entry.hits, id)
		policy.hit(id)
	}
	if len(*policy.memo) < 2048 {
		(*policy.memo)[key] = entry
	}
	return value
}
