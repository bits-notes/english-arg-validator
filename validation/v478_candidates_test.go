package validation

import (
 "encoding/json"
 "os"
 "testing"
 "golang.org/x/text/unicode/norm"
)

func TestV478Candidates(t *testing.T) {
 if os.Getenv("V478_CANDIDATES")=="" {t.Skip("external audit")}
 b,err:=os.ReadFile("../workspace/v478-paths.json");if err!=nil {t.Fatal(err)}
 var groups map[string][]string;if err=json.Unmarshal(b,&groups);err!=nil {t.Fatal(err)}
 out:=map[string][]string{}
 for group,paths:=range groups {for _,path:=range paths {
  b,err:=os.ReadFile(path);if err!=nil {t.Fatal(err)}
  text:=string(b)
  _,_,changed:=v478InputRefusal(norm.NFC.String(text))
  changed=changed || !norm.NFC.IsNormalString(text)
  a,_:=ParseNumberedArgumentAllowingNoConclusions(text)
  steps:=map[int]NumberedArgumentStep{};for _,s:=range a.Steps {steps[s.Number]=s}
  p:=allStrictRules();p.slotNames=schematicNameEvidence(steps);p.vocabulary=vocabularyOf(steps)
  for _,s:=range a.Steps {
   changed=changed || p.v477PluralSubject(s.Statement)!=p.v478OldPluralSubject(s.Statement) || p.v477AdverbialRefused(s.Statement)!=p.v478OldAdverbialRefused(s.Statement)
  }
  if changed {out[group]=append(out[group],path)}
 }}
 b,err=json.Marshal(out);if err!=nil {t.Fatal(err)}
 if err=os.WriteFile("../workspace/v478-candidates.json",b,0600);err!=nil {t.Fatal(err)}
}
