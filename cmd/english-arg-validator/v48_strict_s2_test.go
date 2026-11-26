package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestV48StrictPPRelaxedCLI(t *testing.T) {
	input := "1. Every student is happy in the story.\n2. Alice is a student.\n3. Therefore, Alice is happy in the story. [1,2]\n"
	for _, relaxed := range []bool{false, true} {
		// Explicit --strict: this package's TestMain pins the legacy default for the historical CLI tests.
		args := []string{"--quiet", "--strict"}
		want := exitInvalid
		if relaxed {
			args = append(args, "--strict-pp-relaxed")
			want = exitValid
		}
		var out, err bytes.Buffer
		if code := run(args, strings.NewReader(input), &out, &err); code != want {
			t.Fatalf("relaxed %v: code %d, %s %s", relaxed, code, out.String(), err.String())
		}
	}
	var out, err bytes.Buffer
	run([]string{"--help"}, strings.NewReader(""), &out, &err)
	if strings.Contains(err.String(), "strict-pp-relaxed") {
		t.Fatal("measurement flag leaked into help")
	}
}
