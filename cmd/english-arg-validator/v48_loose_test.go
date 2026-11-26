package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestV48CLI(t *testing.T) {
	const input = "1. Bob dances wildly in the garden.\n2. Therefore, Alice sleeps or Bob dances wildly in the garden. [1]"
	var out, err bytes.Buffer
	if code := run([]string{"--loose", "--strict"}, strings.NewReader(input), &out, &err); code != exitError {
		t.Fatal(code)
	}
	out.Reset()
	err.Reset()
	if code := run([]string{"--loose", "--json"}, strings.NewReader(input), &out, &err); code != exitValid {
		t.Fatalf("%d %s %s", code, &out, &err)
	}
	var got map[string]any
	if e := json.Unmarshal(out.Bytes(), &got); e != nil {
		t.Fatal(e)
	}
	if got["mode"] != "loose" || got["valid"] != true {
		t.Fatal(got)
	}
	warnings := got["warnings"].([]any)
	if len(warnings) != 1 {
		t.Fatal(warnings)
	}
	warning := warnings[0].(map[string]any)
	for _, key := range []string{"step", "rule", "why", "hint"} {
		if _, ok := warning[key]; !ok {
			t.Fatal(key)
		}
	}
	details := got["entailment"].(map[string]any)["details"].(map[string]any)
	step := details["steps"].([]any)[0].(map[string]any)
	for _, key := range []string{"step", "citations", "form", "paraphrase"} {
		if _, ok := step[key]; !ok {
			t.Fatal(key)
		}
	}
	for _, flags := range [][]string{{"--loose"}, {"--loose", "--quiet"}, {"--loose", "--paraphrase"}} {
		out.Reset()
		err.Reset()
		if code := run(flags, strings.NewReader(input), &out, &err); code != exitValid {
			t.Fatal(code)
		}
		for _, want := range []string{"VALID (loose; 1 warnings)", "step 2 reading:", "warning step 2 [cond.coordination_grouping]:"} {
			if !strings.Contains(out.String(), want) {
				t.Fatal(out.String())
			}
		}
		if strings.Count(out.String(), "step 2 reading:") != 1 {
			t.Fatal("duplicate reading")
		}
	}
	for _, flags := range [][]string{{"--strict"}, {"--mode", "legacy"}, {}} {
		out.Reset()
		err.Reset()
		if code := run(flags, strings.NewReader(input), &out, &err); code != exitInvalid {
			t.Fatal(code)
		}
		if strings.Contains(out.String(), "reading:") || strings.Contains(out.String(), "warning step") {
			t.Fatal(out.String())
		}
	}
	out.Reset()
	err.Reset()
	_ = run([]string{"--help"}, strings.NewReader(""), &out, &err)
	if strings.Contains(err.String(), "-mode") || !strings.Contains(err.String(), "-loose") {
		t.Fatal(err.String())
	}
}
