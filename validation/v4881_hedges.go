package validation

import (
	"regexp"
	"strings"
)

var hedgesHeader = regexp.MustCompile(`^Hedges: S[1-9][0-9]* "[^"\r\n]+"(?:; S[1-9][0-9]* "[^"\r\n]+")*$`)
var hedgesStepStart = regexp.MustCompile(`^[0-9]+\.`)

// Hedges are author metadata. Discard them before any argument parser or
// inference pass; do not add vocabulary, steps or inferential assumptions.
func stripHedgesHeader(text string) (string, Result) {
	lines := strings.Split(text, "\n")
	seen, started := false, false
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "Hedges") {
			if seen || started || !hedgesHeader.MatchString(s) {
				return text, Result{Passed: false, Message: `Hedges header syntax: expected one optional line before step 1: Hedges: S1 "words"; S2 "words"`}
			}
			seen = true
			continue
		}
		if hedgesStepStart.MatchString(s) {
			started = true
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n"), Result{Passed: true}
}
