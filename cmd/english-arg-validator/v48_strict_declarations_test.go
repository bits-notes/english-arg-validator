package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestV48StrictVerbFlag(t *testing.T) {
	var out, err bytes.Buffer
	code := run([]string{"--verb", "glorpify:glorpifies", "--emit-header"}, strings.NewReader("1. Alice glorpifies.\n2. Therefore, Alice glorpifies. [1]"), &out, &err)
	if code != 0 || !strings.Contains(out.String(), "Verbs: glorpify:glorpifies") {
		t.Fatalf("code=%d stdout=%s stderr=%s", code, out.String(), err.String())
	}
}
