package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/bits-notes/english-arg-validator/validation"
)

func TestV48LooseWarningReadingText(t *testing.T) {
	var out bytes.Buffer
	printLooseReadings(&out, verdict{Mode: "loose", Warnings: []validation.GateWarning{{Step: 2, Rule: "example", Why: "old explanation", Reading: "Ann sings", Alternative: "Bob dances"}}})
	want := "warning step 2 [example]: certified on: Ann sings; not certified: Bob dances\n"
	if out.String() != want {
		t.Fatalf("got %q; want %q", out.String(), want)
	}
	for _, mode := range []string{"strict", "legacy"} {
		out.Reset()
		printLooseReadings(&out, verdict{Mode: mode, Warnings: []validation.GateWarning{{Reading: "Ann sings"}}})
		if strings.Contains(out.String(), "Ann") {
			t.Fatalf("mode %s printed loose readings", mode)
		}
	}
}
