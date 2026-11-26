package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestV48StrictS4DeclarationsAndAdverbs(t *testing.T) {
	for _, tc := range []struct {
		flags []string
		text  string
		valid bool
	}{
		{[]string{"--name", "Bob"}, "1. Bob sleeps.\n2. Therefore, Bob sleeps. [1]", true},
		// design review split (11/24): "outside" is a frame preposition (soundness veto) and adjective declarations keep the
		// full legacy vetoes, so both stay refused in strict.
		{nil, "Names: Outside\n1. Outside sleeps.\n2. Therefore, Outside sleeps. [1]", false},
		{nil, "Adjectives: trimmed\n1. Alice is trimmed.\n2. Therefore, Alice is trimmed. [1]", false},
		{[]string{"--adverb", "glorpily"}, "1. Alice sleeps glorpily.\n2. Therefore, Alice sleeps glorpily. [1]", true},
		{nil, "Adverbs: briskly\n1. Alice sleeps briskly.\n2. Therefore, Alice sleeps briskly. [1]", true},
		{[]string{"--adverb", "typically"}, "1. Alice sleeps typically.\n2. Therefore, Alice sleeps typically. [1]", false},
		{[]string{"--name", "Every"}, "1. Every sleeps.\n2. Therefore, Every sleeps. [1]", false},
	} {
		var out, err bytes.Buffer
		args := append([]string{"--strict", "--json"}, tc.flags...)
		code := run(args, strings.NewReader(tc.text), &out, &err)
		if (code == 0) != tc.valid {
			t.Errorf("%v %s: code=%d %s %s", args, tc.text, code, &out, &err)
		}
	}
	var out, err bytes.Buffer
	code := run([]string{"--strict", "--name", "Bob", "--adverb", "glorpily", "--emit-header"}, strings.NewReader("1. Bob sleeps glorpily.\n2. Therefore, Bob sleeps glorpily. [1]"), &out, &err)
	if code != 0 || !strings.Contains(out.String(), "Adverbs: glorpily") {
		t.Fatalf("%d %s %s", code, &out, &err)
	}
}
