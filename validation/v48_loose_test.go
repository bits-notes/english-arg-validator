package validation

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

const v48Conditional = "1. Bob dances wildly in the garden.\n2. Therefore, Alice sleeps or Bob dances wildly in the garden. [1]"
const v48Mixed = "1. Ann sings and Bob dances or Cal reads.\n2. Therefore, Ann sings. [1]"

func TestV48LooseFences(t *testing.T) {
	cases := []struct {
		text  string
		valid bool
		rule  string
	}{
		{v48Conditional, true, "cond.coordination_grouping"},
		// design review ruling 11/24: term.opaque_property is a soundness guard and stays a refusal in loose.
		{"1. Every dragon is sought by Alice.\n2. Rex is a dragon.\n3. Therefore, Rex is sought by Alice. [1,2]", false, ""},
		{"1. Bob dances.\n2. Therefore, Alice sleeps. [1]", false, ""},
		// scope.mixed_andor is admitted (design review batch ruling): certified on the parsed reading, with a warning.
		{v48Mixed, true, "scope.mixed_andor"},
		{"1. Bob dances.\n2. Therefore, Alice sleeps or Bob dances. [1]", true, ""},
	}
	for _, tc := range cases {
		r, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: "loose"})
		if r.Passed != tc.valid || v.Passed != tc.valid {
			t.Errorf("%s: %+v", tc.text, v)
		}
		n := 0
		if tc.rule != "" {
			n = 1
		}
		// The named family must be the FIRST warning; later post-certificate warnings may follow.
		if (n == 0 && len(r.Warnings) != 0) || n > 0 && (len(r.Warnings) == 0 || r.Warnings[0].Rule != tc.rule) {
			t.Errorf("warnings: %+v", r.Warnings)
		}
		for _, s := range r.Steps {
			if s.Passed && s.Paraphrase == "" {
				t.Errorf("missing reading: %+v", s)
			}
			// amb.* post-certificate refusals always become warnings (design review default); cond.* may stay.
			if postCertificateRefusal(s.Refusal) && strings.HasPrefix(s.Refusal.Rule, "amb.") && !loosePostCertificateRefusals[s.Refusal.Rule] {
				t.Errorf("post-cert refusal retained: %+v", s)
			}
		}
		if r.Mode != "loose" || v.Details["mode"] != "loose" {
			t.Fatal("missing mode")
		}
		raw, _ := json.Marshal(r)
		if !strings.Contains(string(raw), `"warnings":[`) {
			t.Fatal(string(raw))
		}
	}
}

func TestV48ModesAndBuiltin(t *testing.T) {
	for _, mode := range []string{"", "strict", "legacy", "loose"} {
		opts, _ := json.Marshal(EntailmentGateOptions{Mode: mode})
		spec := BuiltinSpec(BuiltinEntailmentGate)
		spec.Options = opts
		got := Validate(context.Background(), spec, v48Conditional)
		if got.Passed != (mode == "loose") {
			t.Errorf("mode %q: %+v", mode, got)
		}
	}
	r, v := CheckEntailmentGate(v48Conditional, EntailmentGateOptions{Mode: "unknown"})
	if r.Passed || v.Passed || !strings.Contains(v.Message, "unknown") {
		t.Fatal(v)
	}
}

func TestV48LooseTestOnlyFamilies(t *testing.T) {
	// The production map holds design review's batch ruling; a soundness guard must never be in it.
	for _, guard := range []string{"eg.name_witness", "identity.extensional_context", "term.inflection_verbatim", "scope.clause_start"} {
		if looseWarningFamilies[guard] {
			t.Fatalf("soundness guard %s admitted to looseWarningFamilies", guard)
		}
	}
	old := looseWarningFamilies
	t.Cleanup(func() { looseWarningFamilies = old })
	looseWarningFamilies = map[string]bool{"scope.mixed_andor": true}
	r, v := CheckEntailmentGate(v48Mixed, EntailmentGateOptions{Mode: "loose"})
	if !v.Passed || len(r.Warnings) == 0 || r.Warnings[0].Rule != "scope.mixed_andor" {
		t.Fatalf("syntax retry: %+v %+v", r, v)
	}
	if len(r.Steps) != 1 || r.Steps[0].Paraphrase == "" {
		t.Fatal(r)
	}
	spec := BuiltinSpec(BuiltinNumberedArgumentSyntax)
	spec.Options = json.RawMessage(`{"mode":"loose"}`)
	if v := Validate(context.Background(), spec, v48Mixed); !v.Passed {
		t.Fatal(v)
	}
	// An admitted syntax family still cannot make a non sequitur pass.
	bad := strings.Replace(v48Mixed, "Therefore, Ann sings.", "Therefore, Dee sleeps.", 1)
	if _, v := CheckEntailmentGate(bad, EntailmentGateOptions{Mode: "loose"}); v.Passed {
		t.Fatal("warning fabricated a certificate")
	}
	// This catalog example is certified by the existing StrictNotes retry.
	text := "1. The dog is red.\n2. Therefore, something is red. [1]"
	looseWarningFamilies = map[string]bool{"eg.name_witness": true}
	r, v = CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"})
	if !v.Passed || len(r.Warnings) != 1 || r.Warnings[0].Rule != "eg.name_witness" || r.Steps[0].Paraphrase == "" {
		t.Fatalf("entailment retry: %+v %+v", r, v)
	}
	looseWarningFamilies = map[string]bool{}
	if _, v = CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"}); v.Passed {
		t.Fatal("empty map relaxed legacy failure")
	}
}

func TestV48LooseFallbackAndInput(t *testing.T) {
	arg := "1. Bob dances.\n2. Therefore, Bob dances. [1]"
	r, v := allStrictRules().checkEntailmentGate(arg, numberedArgumentOptions{})
	r.Steps[0].Paraphrase = ""
	r, v = finishLooseGate(arg, allStrictRules(), EntailmentGateOptions{}, r, v)
	if !v.Passed || !strings.Contains(r.Steps[0].Paraphrase, "Bob dances") {
		t.Fatal(r)
	}
	_, v = CheckEntailmentGate("1. Bob danc\u200bes.\n2. Therefore, Bob dances. [1]", EntailmentGateOptions{Mode: "loose"})
	if v.Passed {
		t.Fatal("input refusal relaxed")
	}
}
