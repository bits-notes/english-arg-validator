package validation

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestV4881FollowupSeals(t *testing.T) {
	for _, p := range []string{
		"sings and dances", "Alice runs and Carol walks", "likes that book and sings", "That student sings and dances", "will sing and Carol dances", "wants to sing and dances",
		"pursued the vision and wowed the world",
		"The mechanic cleaned the chain, replaced a worn cable, tested both brakes, and left the finished bicycle beside the front desk",
		"leaves after Carol arrives", "sings while Carol dances", "is past the point where repair is economical", "gains patrons if the city opens late",
		"The retention ground alone justifies the proposed pilot",
		"The proposed pilot is useful", "After Carol arrives, Alice leaves",
		"Waiting is not free and has its own cost that is quieter and does not show up on a mortgage statement",
		"By the time we flew home we had stopped being surprised by it",
		"A four-day week is now a stated preference among a large share of candidates in exit surveys conducted by the regional HR consortium, and would let the City compete on a dimension that costs nothing in base salary",
	} {
		if sealMultiClause(p) {
			t.Errorf("single claim refused: %q", p)
		}
	}
	for word := range sealConditionalWords {
		if !sealSubordinators[word] {
			t.Errorf("v48.6 conditional marker missing: %s", word)
		}
	}
	for _, mode := range []string{"strict", "loose"} {
		for _, p := range []string{"pursued the vision and wowed the world", "leaves after Carol arrives", "sings while Carol dances", "is past the point where repair is economical", "gains patrons if the city opens late"} {
			s := "Alice [" + p + "]"
			_, r := CheckEntailmentGate("1. "+s+".\n2. Therefore, "+s+". [1]", EntailmentGateOptions{Mode: mode})
			if !r.Passed {
				t.Errorf("%s %q: %s", mode, p, r.Message)
			}
		}
	}
}

func TestV4881Hedges(t *testing.T) {
	for _, mode := range []string{"strict", "loose"} {
		for _, body := range []string{
			"1. Alice is happy.\n2. Therefore, Alice is happy. [1]",
			"1. Alice is happy.\n2. Therefore, Bob is rich. [1]",
		} {
			wantReport, want := CheckEntailmentGate(body, EntailmentGateOptions{Mode: mode})
			with := "Hedges: S1 \"probably\"; S2 \"perhaps\"\n" + body
			gotReport, got := CheckEntailmentGate(with, EntailmentGateOptions{Mode: mode})
			if !reflect.DeepEqual(wantReport, gotReport) || !reflect.DeepEqual(want, got) {
				t.Errorf("%s header changed result: %s / %s", mode, want.Message, got.Message)
			}
			spec := BuiltinSpec(BuiltinNumberedArgumentSyntax)
			spec.Options, _ = json.Marshal(map[string]string{"mode": mode})
			a, b := Validate(context.Background(), spec, body), Validate(context.Background(), spec, with)
			if !reflect.DeepEqual(a, b) {
				t.Errorf("%s header changed syntax: %+v / %+v", mode, a, b)
			}
		}
		for _, header := range []string{"Hedges: S0 \"perhaps\"", "Hedges: S1 perhaps", "Hedges: S1 \"\"", "Hedges: S1 \"perhaps\";", "Hedges: S1 \"perhaps\"\nHedges: S2 \"maybe\""} {
			_, r := CheckEntailmentGate(header+"\n1. Alice is happy.\n2. Therefore, Alice is happy. [1]", EntailmentGateOptions{Mode: mode})
			if r.Passed || !strings.Contains(r.Message, "Hedges header syntax") {
				t.Errorf("%s malformed header: %+v", mode, r)
			}
		}
		body := "1. Alice is happy.\n2. Therefore, Alice is happy. [1]"
		for _, prefix := range []string{"Names: Alice\nHedges: S1 \"perhaps\"\n", "Hedges: S1 \"perhaps\"\nNames: Alice\n"} {
			want, wr := CheckEntailmentGate("Names: Alice\n"+body, EntailmentGateOptions{Mode: mode})
			got, gr := CheckEntailmentGate(prefix+body, EntailmentGateOptions{Mode: mode})
			if !reflect.DeepEqual(want, got) || !reflect.DeepEqual(wr, gr) {
				t.Errorf("%s declarations/header changed result", mode)
			}
		}
		_, late := CheckEntailmentGate(body+"\nHedges: S1 \"perhaps\"", EntailmentGateOptions{Mode: mode})
		if late.Passed || !strings.Contains(late.Message, "Hedges header syntax") {
			t.Errorf("%s accepted late header", mode)
		}
	}
}

func TestV4881CorrectSealDiagnostic(t *testing.T) {
	for _, mode := range []string{"strict", "loose"} {
		body := "1. \"The retention ground alone justifies the proposed pilot\".\n2. \"Alice sings; Carol dances\".\n3. Therefore, \"The retention ground alone justifies the proposed pilot\". [1]"
		r, result := CheckEntailmentGate(body, EntailmentGateOptions{Mode: mode})
		if result.Passed || !v4881Rule(r, sealMultiClauseRule, 2) || !strings.Contains(result.Message, "Alice sings; Carol dances") {
			t.Errorf("%s wrong seal diagnostic: %s", mode, result.Message)
		}
	}
}
