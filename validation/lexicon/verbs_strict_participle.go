package lexicon

// IsStrictParticiple recognizes only the participle column, not finite forms.
func IsStrictParticiple(word string) bool {
	for _, forms := range strictVerbs {
		for _, participle := range forms.Participle {
			if participle == word {
				return true
			}
		}
	}
	return false
}
