package validation

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Opt-in inventory: scan every declaration line, even in otherwise invalid files.
// Count a file once per (typed entry, target, distance), per set.
func TestV4781SweepDeclarationCost(t *testing.T) {
	if os.Getenv("V4781_SWEEP") == "" {
		t.Skip("set V4781_SWEEP=1 for the six external sweep sets")
	}
	base := filepath.Join(corporaRoot(t), "fol-check")
	sets := []struct{ name, pattern string }{
		{"probes", base + "/v45/chunks/probes.part.??"},
		{"aisafety", base + "/v45/chunks/aisafety.part.??"},
		{"corpus", base + "/v45/chunks/corpus.part.??"},
		{"mutants", base + "/sweep-v45mut/c300.??"},
		{"historical", filepath.Join(corporaRoot(t), "la2-launch", "v47sweep", "historical.list")},
		{"pages", filepath.Join(corporaRoot(t), "la2-launch", "v47sweep", "pages.list")},
	}
	var out strings.Builder
	fmt.Fprintln(&out, "| Set | Files | Files with declarations | Declaration lines | Matched files |\n|---|---:|---:|---:|---:|")
	var rows []string
	for _, set := range sets {
		lists, err := filepath.Glob(set.pattern)
		if err != nil || len(lists) == 0 {
			t.Fatalf("lists %s: %v", set.name, err)
		}
		files := map[string]bool{}
		for _, list := range lists {
			b, err := os.ReadFile(list)
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range strings.Split(strings.TrimSpace(string(b)), "\n") {
				if !filepath.IsAbs(file) {
					file = filepath.Join(base, file)
				}
				files[file] = true
			}
		}
		counts := map[string]int{}
		declared, lines, matched := 0, 0, 0
		for file := range files {
			b, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			hits := map[string]bool{}
			has := false
			for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
				m := declarationHeader.FindStringSubmatch(strings.TrimSpace(line))
				if m == nil {
					continue
				}
				lines++
				has = true
				for _, entry := range strings.Split(m[2], ",") {
					entry = strings.TrimSpace(entry)
					for _, part := range declarationParts(entry) {
						key := declarationKey(part)
						for _, f := range declarationFunctionWords {
							distance := ""
							if key == f {
								distance = "exact"
							} else if len(f) >= 4 && v477Near(key, f) {
								distance = "edit-distance-1"
							}
							if distance != "" {
								hits[fmt.Sprintf("| %s | %s | `%s` | `%s` |", set.name, distance, entry, f)] = true
							}
						}
					}
				}
			}
			if has {
				declared++
			}
			if len(hits) > 0 {
				matched++
			}
			for hit := range hits {
				counts[hit]++
			}
		}
		fmt.Fprintf(&out, "| %s | %d | %d | %d | %d |\n", set.name, len(files), declared, lines, matched)
		for hit, n := range counts {
			rows = append(rows, fmt.Sprintf("%s %d |", hit, n))
		}
	}
	sort.Strings(rows)
	fmt.Fprintln(&out, "\n| Set | Match | Declared entry | Function word | File count |\n|---|---|---|---|---:|")
	for _, row := range rows {
		fmt.Fprintln(&out, row)
	}
	if err := os.WriteFile("../workspace/v4781-cost.md", []byte(out.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
