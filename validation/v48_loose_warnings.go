package validation

import "strings"

// Attribute each source warning independently to every certificate using it.
// Render with that certificate alone: different uses can select different
// groupings of the same premise. Dedupe only after attribution and rendering.
func attributeLooseWarnings(warnings []GateWarning, lines map[int]NumberedArgumentStep, certificates []EntailmentGateStepReport) []GateWarning {
	out := []GateWarning{}
	type key struct {
		step                 int
		reading, alternative string
	}
	seen := map[key]int{}
	appendWarning := func(w GateWarning) {
		k := key{w.Step, w.Reading, w.Alternative}
		if i, ok := seen[k]; ok {
			for _, rule := range out[i].Rules {
				if rule == w.Rule {
					return
				}
			}
			out[i].Rules = append(out[i].Rules, w.Rule)
			return
		}
		w.Rules = []string{w.Rule}
		seen[k] = len(out)
		out = append(out, w)
	}
	for _, original := range warnings {
		line := original.Step
		if original.Line != 0 {
			line = original.Line
		}
		if strings.HasPrefix(original.Rule, "cond.") {
			source := looseWarningSource(original, lines)
			step := lines[original.Step]
			ids := append([]int{original.Step}, step.Citations...)
			for _, span := range step.Ranges {
				for id := span[0]; id <= span[1]; id++ {
					ids = append(ids, id)
				}
			}
			for _, id := range ids {
				if strings.Contains(looseClean(lines[id].Statement), source) {
					line = id
					break
				}
			}
		}
		found := false
		sourceWarning := original
		if original.Line != 0 {
			sourceWarning.Step = original.Line
		}
		for _, c := range certificates {
			if !looseCertificateUses(c, original.Step) {
				continue
			}
			if strings.HasPrefix(original.Rule, "cond.") && c.Step != original.Step {
				continue
			}
			if original.Line != 0 && original.Line != original.Step && c.Step != original.Step {
				continue
			}
			one := []GateWarning{sourceWarning}
			populateLooseReadings(one, lines, []EntailmentGateStepReport{c})
			one[0].Step, one[0].Line = c.Step, line
			appendWarning(one[0])
			found = true
		}
		if !found {
			// Preserve existing warning presence even on a failed argument or
			// an unused premise. There is no certificate to reattribute to.
			one := []GateWarning{sourceWarning}
			populateLooseReadings(one, lines, nil)
			one[0].Step = original.Step
			one[0].Line = line
			appendWarning(one[0])
		}
	}
	return out
}
