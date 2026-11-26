package validation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Optional external-corpus audit. Paths and outputs live in ignored workspace.
func TestV478Audit(t *testing.T) {
	outPath := os.Getenv("V478_AUDIT_OUT")
	if outPath == "" {
		t.Skip("set V478_AUDIT_OUT")
	}
	b, err := os.ReadFile(filepath.Join("testdata", "corpus", "argcheck-v47-8", "v478-candidates.json"))
	if err != nil {
		t.Fatal(err)
	}
	var groups map[string][]string
	if err = json.Unmarshal(b, &groups); err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	enc := json.NewEncoder(out)
	for group, paths := range groups {
		for _, path := range paths {
			b, err := os.ReadFile(filepath.Join(corporaRoot(t), path))
			if err != nil {
				t.Fatal(err)
			}
			r, v := CheckEntailmentGate(string(b))
			if err = enc.Encode(struct {
				Group, Path string
				Passed      bool
				Report      EntailmentGateReport
			}{group, path, v.Passed, r}); err != nil {
				t.Fatal(err)
			}
		}
	}
}
