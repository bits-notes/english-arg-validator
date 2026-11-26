package validation

import "testing"

func TestV472ObjectDomainControls(t *testing.T) {
	for _, text := range []string{
		"1. Alice greets every dog.\n2. Rex is a dog.\n3. Therefore, Alice greets Rex. [1,2]",
		// Copied verbatim from ace-probes/S3-3.txt and S7-3.txt.
		"1. Every student admires every teacher.\n2. Therefore, Every teacher is such that every student admires that teacher. [1]",
		"1. Alice greets no tyrant.\n2. Bob is a tyrant.\n3. Therefore, It is not the case that Alice greets Bob. [1,2]",
		"1. Every robot admires every teacher.\n2. Therefore, every teacher is such that every robot admires that teacher. [1]",
		"1. Every teacher greets every student.\n2. Therefore, every student is such that every teacher greets that student. [1]",
		"1. Every dog admires every robot.\n2. Therefore, every robot is such that every dog admires that robot. [1]",
		"1. Ada beats every student.\n2. Ada is not a student.\n3. Therefore, Ada beats every student. [1]",
		"1. Ada beats every student.\n2. If the lamp is lit, then Ada is a student.\n3. Therefore, Ada beats every student. [1]",
		"1. Every student is such that Ada beats that student.\n2. Ada is a student.\n3. Therefore, Ada beats Ada. [1,2]",
	} {
		if _, res := CheckEntailmentGate(text); !res.Passed {
			t.Errorf("control refused: %s: %s", text, res.Message)
		}
	}
}
