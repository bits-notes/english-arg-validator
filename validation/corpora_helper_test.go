package validation

import (
	"os"
	"testing"
)

// corporaRoot returns $ARGCHECK_CORPORA (the directory holding the bar-round and bench corpora),
// or skips the test when it is unset.
func corporaRoot(t testing.TB) string {
	t.Helper()
	root := os.Getenv("ARGCHECK_CORPORA")
	if root == "" {
		t.Skip("set ARGCHECK_CORPORA to run external corpus tests")
	}
	return root
}
