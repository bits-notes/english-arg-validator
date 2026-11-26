package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const declarationArgument = "1. If X sleeps, then X rests.\n2. Schmingus Flerbbus sleeps.\n3. Therefore, Schmingus Flerbbus rests. [1,2]"

func TestV472CLI(t *testing.T) {
	for _, args := range [][]string{{"--name", "Schmingus,Flerbbus"}, {"--name", "Schmingus", "--name", "Flerbbus", "--paraphrase"}, {"--name", "Flerbbus", "--quiet"}, {"--name", "Flerbbus", "--json"}} {
		var out, err bytes.Buffer
		code := run(args, strings.NewReader("Names: Schmingus\n"+declarationArgument), &out, &err)
		if code != 0 {
			t.Fatalf("%v: %d %s %s", args, code, out.String(), err.String())
		}
		if args[len(args)-1] == "--json" {
			var v map[string]any
			if json.Unmarshal(out.Bytes(), &v) != nil || v["declarations"] == nil {
				t.Fatal(out.String())
			}
		} else if !strings.Contains(out.String(), "declared: names") {
			t.Fatal(out.String())
		}
	}
	var out, err bytes.Buffer
	if code := run([]string{"--emit-header", "--name", "Flerbbus"}, strings.NewReader("Names: Schmingus\n"+declarationArgument), &out, &err); code != 0 {
		t.Fatal(err.String())
	}
	saved := out.String()
	out.Reset()
	if strings.Count(saved, "Names:") != 1 {
		t.Fatal(saved)
	}
	if code := run([]string{"--json"}, strings.NewReader(saved), &out, &err); code != 0 {
		t.Fatal(out.String())
	}
	out.Reset()
	if code := run([]string{"--noun", "people", "--json"}, strings.NewReader(declarationArgument), &out, &err); code != 1 || !strings.Contains(out.String(), "decl.") {
		t.Fatal(code, out.String(), err.String())
	}
	out.Reset()
	if code := run([]string{"--name", "Unusedname"}, strings.NewReader("1. Alice sleeps.\n2. Alice sleeps. [1]"), &out, &err); code != 0 || !strings.Contains(out.String(), "warning: unused") {
		t.Fatal(code, out.String())
	}
}

func TestPlacesFlag(t *testing.T) {
	text := "1. Every student is such that that student sleeps in Avonlea.\n2. Alice is a student.\n3. Alice sleeps in Avonlea. [1,2]"
	for _, args := range [][]string{{"--place", "Avonlea"}, {"--place", "Avonlea", "--emit-header"}} {
		var out, err bytes.Buffer
		if code := run(args, strings.NewReader(text), &out, &err); code != 0 {
			t.Fatalf("code=%d: %s / %s", code, &out, &err)
		}
		if len(args) == 3 && !strings.Contains(out.String(), "Places: Avonlea") {
			t.Fatal(out.String())
		}
	}
}
