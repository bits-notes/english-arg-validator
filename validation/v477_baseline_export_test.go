package validation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV477SweepExport(t *testing.T) {
	if os.Getenv("V477_SWEEP_OUT") == "" {
		t.Skip("set V477_SWEEP_OUT to export baseline corpus verdicts")
	}
	out, err := os.Create(os.Getenv("V477_SWEEP_OUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	enc := json.NewEncoder(out)
	err = filepath.WalkDir(filepath.Join(corporaRoot(t), "bar-rounds"), func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.Contains(path, "/attempts/") || !strings.HasSuffix(path, ".txt") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		r, v := CheckEntailmentGate(string(b), EntailmentGateOptions{})
		return enc.Encode(struct {
			Path   string
			Passed bool
			Report EntailmentGateReport
		}{path, v.Passed, r})
	})
	if err != nil {
		t.Fatal(err)
	}
}
