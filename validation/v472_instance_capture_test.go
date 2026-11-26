package validation

import (
	"strings"
	"testing"
)

func TestV472InstanceCapture(t *testing.T) {
	frames := []string{
		"Every situation in which X is bad is a situation in which we ought to prevent X",
		"If X is bad and X is cheaply preventable, then we ought to prevent X",
		"Every death is such that if X causes that death, then X is guilty",
	}
	terms := []string{"the death in that situation", "the death of Y", "it", "the same death", "such a death", "the death of this child", "the cause of that death", "the death of those children", "the death of these children", "its death", "they", "them", "her death", "the child who is such that it sleeps", "the child is such that Alice sleeps"}
	for _, frame := range frames {
		for _, term := range terms {
			t.Run(frame+"/"+term, func(t *testing.T) {
				report, result := CheckEntailmentGate("1. " + frame + ".\n2. Therefore, " + strings.ReplaceAll(frame, "X", term) + ". [1]")
				if result.Passed || !strings.Contains(result.Message, "instance.capture") || len(report.Steps) == 0 {
					t.Fatalf("missing capture refusal: %+v", result)
				}
				refusal := report.Steps[0].Refusal
				if refusal == nil || refusal.Rule != "instance.capture" || refusal.Why != instanceCaptureWhy || refusal.Hint != instanceCaptureHint {
					t.Fatalf("wrong structured refusal: %+v", refusal)
				}
			})
		}
	}
	for _, term := range []string{"the death of the child", "Alice", "Schmingus"} {
		frame := frames[0]
		report, result := CheckEntailmentGate("Names: Schmingus\n1. " + frame + ".\n2. Therefore, " + strings.ReplaceAll(frame, "X", term) + ". [1]")
		if !result.Passed || report.Steps[0].Form != "schematic instantiation of a premise" {
			t.Fatal(result.Message)
		}
	}
	// design-review: a refused construction can't enter through the substituted term. A PP-bearing description is not an
	// admissible singular term, and every numbered statement (the instance included) is still checked by the amb.* guards.
	for _, frame := range []string{"If Alice sees X, then Alice greets X", frames[0]} {
		_, result := CheckEntailmentGate("1. " + frame + ".\n2. Therefore, " + strings.ReplaceAll(frame, "X", "the guard with the telescope") + ". [1]")
		if result.Passed {
			t.Fatalf("PP-bearing instance certified: %s", frame)
		}
	}
	// Literal anaphors in a scaffold are not substituted terms.
	report, result := CheckEntailmentGate("1. Every death is such that if X causes that death, then X is guilty.\n2. Therefore, every death is such that if Alice causes that death, then Alice is guilty. [1]")
	if strings.Contains(result.Message, "instance.capture") {
		t.Fatalf("literal frame refused: %+v", report)
	}
}

func TestV472InstanceCaptureWordBoundaries(t *testing.T) {
	for _, value := range []string{"the itinerary", "Theseus", "the mother", "the sameer"} {
		if instanceCaptureValue(value) {
			t.Errorf("substring refused: %s", value)
		}
	}
	for variable := range schematicVariableMarkers {
		marked, _ := replaceSchematicAlphabet("the death of "+string(variable), true)
		if !instanceCaptureValue(marked) {
			t.Errorf("variable missed: %c", variable)
		}
	}
}

func TestV472InstanceCaptureScaffoldBinder(t *testing.T) {
	const frame = "Every death is such that if X causes that death, then X is guilty"
	for _, term := range []string{"the cause of every death", "the cause of all deaths", "the cause of some death", "the cause of any death", "the cause of no death"} {
		_, result := CheckEntailmentGate("1. " + frame + ".\n2. Therefore, " + strings.ReplaceAll(frame, "X", term) + ". [1]")
		if result.Passed || !strings.Contains(result.Message, "instance.capture") {
			t.Fatalf("%s: %s", term, result.Message)
		}
	}
}

func TestV472InstanceCaptureMultipleVariables(t *testing.T) {
	for _, target := range []string{"Alice admires the same child", "the same child admires Alice", "the death of U admires Bob"} {
		_, result := CheckEntailmentGate("1. X admires Y.\n2. Therefore, " + target + ". [1]")
		if result.Passed || !strings.Contains(result.Message, "instance.capture") {
			t.Fatalf("%s: %s", target, result.Message)
		}
	}
	// A repeated variable must still have a uniform literal substitution before
	// this guard attributes the failure to capture.
	_, result := CheckEntailmentGate("1. X admires X.\n2. Therefore, Alice admires the same child. [1]")
	if result.Passed || strings.Contains(result.Message, "instance.capture") {
		t.Fatalf("nonuniform match: %s", result.Message)
	}
}
