package validation

import (
	"strings"
	"testing"
)

func TestV47910EmbeddedOperands(t *testing.T) {
	p := allStrictRules()
	for _, clause := range []string{"Alice's claim is that Carol sleeps", "Alice believes that Carol sleeps", "Alice is glad that Carol sleeps", "Alice wonders whether Carol sleeps", "Alice knows who sleeps", "Alice wants Carol to sleep", "it is good for Carol to sleep"} {
		for _, op := range []string{"and", "or"} {
			for _, intro := range []bool{false, true} {
				for _, s := range []string{clause + " " + op + " Bob dances", "Bob dances " + op + " " + clause} {
					if !p.v4798CoordinationRefused(s, intro) {
						t.Errorf("embedded operand admitted: %s intro=%v", s, intro)
					}
				}
				if p.v4798CoordinationRefused("("+clause+") "+op+" (Bob dances)", intro) {
					t.Errorf("grouped clause refused: %s", clause)
				}
			}
		}
	}
	for _, clause := range []string{"Alice likes that book", "Alice is glad"} {
		if p.v4798CoordinationRefused(clause+" and Bob dances", true) {
			t.Errorf("control refused: %s", clause)
		}
	}
}

func TestV47910SubjectInterior(t *testing.T) {
	p := allStrictRules()
	for _, np := range []string{"Nobody's friend", "Alice's every student", "the friend of nobody", "the end of everything", "the two students", "Alice's 17 friends", "the friend of anyone", "the many dogs"} {
		if !p.v4798CoordinationRefused(np+" is happy and Bob is rich", false) {
			t.Errorf("quantified NP accepted: %s", np)
		}
	}
	for _, np := range []string{"Bob's friend", "the old dog", "Alice's friend", "the sequence of the deals"} {
		if p.v4798CoordinationRefused(np+" is happy and Bob is rich", false) {
			t.Errorf("definite refused: %s", np)
		}
	}
}

func TestV47910PlainRoutes(t *testing.T) {
	for _, clause := range []string{"Bob'll leave", "Bob’d be home", "Bob'ld be home", "Bob’ll leave", "Bob'd be home", "Bob’ld be home", "Bob tends to sleep"} {
		if allStrictRules().v4798PlainClause(strings.ToLower(clause)) {
			t.Errorf("plain: %s", clause)
		}
		for name, text := range map[string]string{
			"MT": "1. If Alice is home, then " + clause + ".\n2. It is not the case that " + clause + ".\n3. Therefore, it is not the case that Alice is home. [1,2]",
			"CP": "1. If Alice is home, then " + clause + ".\n2. Therefore, if it is not the case that " + clause + ", then it is not the case that Alice is home. [1]",
			"DS": "1. Alice sleeps or " + clause + ".\n2. It is not the case that Alice sleeps.\n3. Therefore, " + clause + ". [1,2]",
			"DD": "1. If Alice is home, then " + clause + ".\n2. If Carol is home, then Dave sleeps.\n3. Either it is not the case that " + clause + " or it is not the case that Dave sleeps.\n4. Therefore, either it is not the case that Alice is home or it is not the case that Carol is home. [1,2,3]",
		} {
			t.Run(clause+"/"+name, func(t *testing.T) {
				_, v := CheckEntailmentGate(text)
				if v.Passed {
					t.Fatal("nonplain inference accepted")
				}
			})
		}
	}
}

func TestV47910BareTailModifiers(t *testing.T) {
	for _, clause := range []string{"Bob only dances in the garden", "Bob dances only in the garden", "Bob rarely dances today", "Bob dances twice", "Bob dances at least twice"} {
		p := allStrictRules()
		if !p.v4798CoordinationRefusedExcept("Alice sleeps or "+strings.ToLower(clause), true, strings.ToLower(clause)) || p.v4798CoordinationRefused("Alice sleeps or ("+strings.ToLower(clause)+")", true) {
			t.Errorf("modifier grouping contract: %s", clause)
		}
		// Preverbal adverbs are already refused by the independent clause-start
		// grammar, even when grouped. Preserve that refusal rather than relax it.
		preverb := strings.HasPrefix(clause, "Bob only") || strings.HasPrefix(clause, "Bob rarely")
		wantRule := "cond.coordination_grouping"
		if preverb {
			wantRule = "scope.clause_start"
		}
		text := "1. " + clause + ".\n2. Therefore, Alice sleeps or " + clause + ". [1]"
		r, v := CheckEntailmentGate(text)
		if v.Passed || !strings.Contains(strings.Join(docRules(r), " ")+v.Message, wantRule) {
			t.Errorf("modified tail admitted or wrong diagnostic: %s: %s", clause, v.Message)
		}
		text = "1. " + clause + ".\n2. Therefore, Alice sleeps or (" + clause + "). [1]"
		_, v = CheckEntailmentGate(text)
		if v.Passed == preverb {
			t.Errorf("grouped modifier refused: %s: %s", clause, v.Message)
		}
	}
}
