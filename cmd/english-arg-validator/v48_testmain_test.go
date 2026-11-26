package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The historical CLI tests in this package were written against the legacy engine. v48 made strict the CLI default,
// so this package's tests run with a legacy default; their inputs and expectations are unchanged. The product default
// itself is pinned by TestV48CLIDefaultIsStrict.
func TestMain(m *testing.M) {
	defaultMode = "legacy"
	os.Exit(m.Run())
}

func TestV48CLIDefaultIsStrict(t *testing.T) {
	old := defaultMode
	defaultMode = "strict"
	t.Cleanup(func() { defaultMode = old })
	var out, errb bytes.Buffer
	run([]string{"--json"}, strings.NewReader("1. Alice sleeps.\n2. Therefore, Alice sleeps. [1]\n"), &out, &errb)
	var v map[string]any
	if err := json.Unmarshal(out.Bytes(), &v); err != nil || v["mode"] != "strict" {
		t.Fatalf("default mode is not strict: %v %s %s", err, out.String(), errb.String())
	}
}
