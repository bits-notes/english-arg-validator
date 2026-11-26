// Command english-arg-validator (formerly argcheck) reports whether a numbered argument has syntactically
// transparent validity under the deterministic entailment gate.
//
// The local backend checks numbered_argument_syntax, then the entailment gate.
// --prod asks a remote validate endpoint (MCP) instead; --both runs each
// and flags divergence.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/bits-notes/english-arg-validator/validation"
)

const (
	exitValid     = 0
	exitInvalid   = 1
	exitError     = 2
	exitDivergent = 3
)

// check mirrors a check in the remote validate endpoint response.
type check struct {
	Passed  bool           `json:"passed"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// verdict mirrors the remote validate endpoint response shape plus provenance.
// Verdict words. A failing argument is NOT CERTIFIED, not INVALID: english-arg-validator
// found no accepted rule for some step, which does not show the argument is
// invalid.
const (
	verdictValid        = "VALID"
	verdictNotCertified = "NOT CERTIFIED"
)

func verdictWord(valid bool) string {
	if valid {
		return verdictValid
	}
	return verdictNotCertified
}

type verdict struct {
	Mode         string                        `json:"mode"`
	Warnings     []validation.GateWarning      `json:"warnings"`
	Declarations *validation.DeclarationReport `json:"declarations,omitempty"`
	Valid        bool                          `json:"valid"`
	Verdict      string                        `json:"verdict"`
	Argument     *validation.NumberedArgument  `json:"argument,omitempty"`
	Syntax       check                         `json:"syntax"`
	Entailment   *check                        `json:"entailment,omitempty"`
	Catalog      string                        `json:"entailment_catalog"`
	// Inert lists conclusions whose full citation set fails but a proper
	// subset passes a known form. Local backend only; advisory.
	Inert   []validation.InertCitationReport `json:"inert_citations,omitempty"`
	Backend string                           `json:"backend"`
	Version string                           `json:"version"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// defaultMode is the gate mode when no --strict/--loose/--mode flag is given. Strict is the product default (v48).
// The package's historical CLI tests pin "legacy" in TestMain (v48_testmain_test.go).
var defaultMode = "strict"

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("english-arg-validator", flag.ContinueOnError)
	flags.SetOutput(stderr)
	relaxed := flags.Bool("strict-pp-relaxed", false, "internal PP measurement switch")
	loose := flags.Bool("loose", false, "certify one reading and print it, with ambiguity warnings")
	strict := flags.Bool("strict", false, "use strict mode (default)")
	mode := flags.String("mode", defaultMode, "internal regression mode")
	var vocabulary validation.Vocabulary
	flags.Func("adverb", "declare a strict manner adverb (repeatable; comma lists accepted)", func(s string) error { vocabulary.Adverbs = append(vocabulary.Adverbs, s); return nil })
	flags.Func("verb", "declare verb base or base:third (repeatable; comma lists accepted)", func(s string) error { vocabulary.Verbs = append(vocabulary.Verbs, s); return nil })
	flags.Func("name", "declare names (repeatable; comma lists accepted)", func(s string) error { vocabulary.Names = append(vocabulary.Names, s); return nil })
	flags.Func("place", "declare literal places (repeatable; comma lists accepted)", func(s string) error { vocabulary.Places = append(vocabulary.Places, s); return nil })
	flags.Func("noun", "declare singular count nouns (repeatable; comma lists accepted)", func(s string) error { vocabulary.Nouns = append(vocabulary.Nouns, s); return nil })
	flags.Func("adjective", "declare general adjectives, not distributive predicates (repeatable; comma lists accepted)", func(s string) error { vocabulary.Adjectives = append(vocabulary.Adjectives, s); return nil })
	flags.Func("plural-noun", "declare plural/mass detection vocabulary (repeatable; comma lists accepted)", func(s string) error { vocabulary.PluralNouns = append(vocabulary.PluralNouns, s); return nil })
	emitHeader := flags.Bool("emit-header", false, "print the argument with the merged declaration header")
	paraphrase := flags.Bool("paraphrase", false, "print the certified reading of each passed step")
	jsonOut := flags.Bool("json", false, "print machine-readable JSON")
	prod := flags.Bool("prod", false, "check against the remote MCP endpoint configured via EAV_REMOTE_URL and EAV_REMOTE_TOOL")
	both := flags.Bool("both", false, "check locally and against the remote endpoint; exit 3 if they disagree")
	version := flags.Bool("version", false, "print the catalog and build version and exit")
	forms := flags.Bool("forms", false, "list the accepted inference forms and exit")
	quiet := flags.Bool("quiet", false, "print the verdict plus any declaration summary/warnings (DIVERGENT with --both on disagreement)")
	flags.Usage = func() {
		fmt.Fprintln(stderr, `usage: english-arg-validator [--json|--quiet] [--prod|--both] [file|-]

Reads a numbered argument (file, or stdin) in the gate's format:
  1. Premise statement.
  2. Another premise.
  3. Therefore, conclusion. [1,2]

Optional Names:, Places:, Nouns:, Adjectives: and Plural nouns: headers precede line 1.
Entries are alphabetic tokens, optionally hyphenated, separated by commas.
Declarations extend vocabulary only; closed words and semantic lists stay closed.
Use --emit-header [declaration flags] FILE to save a self-contained argument.
Unused declarations produce warnings.

Derived steps require terminal citations. Therefore, So, Thus, and Hence are
optional leading markers (case-insensitive, with an optional comma).

Clauses must match word for word (after case and whitespace normalization).
This is deliberate and will not change: if two wordings mean the same thing,
state that as a premise.

Exit 0 valid, 1 invalid, 2 error, 3 local/remote divergence (--both).`)
		help := flag.NewFlagSet("help", flag.ContinueOnError)
		help.SetOutput(stderr)
		flags.VisitAll(func(f *flag.Flag) {
			if f.Name != "mode" && f.Name != "strict-pp-relaxed" {
				help.Var(f.Value, f.Name, f.Usage)
			}
		})
		help.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return exitError
	}
	if *loose && *strict {
		fmt.Fprintln(stderr, "--loose and --strict cannot be combined")
		return exitError
	}
	if *mode != "strict" && *mode != "loose" && *mode != "legacy" {
		fmt.Fprintln(stderr, "unknown gate mode:", *mode)
		return exitError
	}
	if *loose {
		*mode = "loose"
	}
	if *strict {
		*mode = "strict"
	}
	if *version {
		fmt.Fprintf(stdout, "entailment gate catalog %s (%s)\n", validation.EntailmentGateCatalogVersion, localVersion())
		return exitValid
	}
	if *forms {
		fmt.Fprintf(stdout, "entailment gate catalog %s (%s)\n", validation.EntailmentGateCatalogVersion, localVersion())
		for _, name := range validation.EntailmentGateForms() {
			fmt.Fprintln(stdout, "  "+name)
		}
		return exitValid
	}
	if flags.NArg() > 1 {
		flags.Usage()
		return exitError
	}

	var remoteURL, remoteTool string
	if *prod || *both {
		remoteURL = remoteSetting(settingRemoteURL)
		if remoteURL == "" {
			fmt.Fprintln(stderr, "english-arg-validator: --prod and --both require EAV_REMOTE_URL (environment or "+configPathHint()+")")
			return exitError
		}
		remoteTool = remoteSetting(settingRemoteTool)
		if remoteTool == "" {
			fmt.Fprintln(stderr, "english-arg-validator: --prod and --both require EAV_REMOTE_TOOL (environment or "+configPathHint()+")")
			return exitError
		}
	}

	input, err := readInput(flags.Arg(0), stdin)
	if err != nil {
		fmt.Fprintln(stderr, "english-arg-validator:", err)
		return exitError
	}
	argument := strings.TrimSpace(input)
	if argument == "" {
		fmt.Fprintln(stderr, "english-arg-validator: argument is empty")
		return exitError
	}

	if *emitHeader {
		emitted, r := validation.EmitDeclarationHeader(argument, vocabulary)
		if *mode == "strict" {
			emitted, r = validation.EmitStrictDeclarationHeader(argument, vocabulary)
		}
		if !r.Passed {
			fmt.Fprintln(stderr, r.Message)
			return exitInvalid
		}
		fmt.Fprint(stdout, emitted)
		return exitValid
	}
	if *relaxed && (*prod || *both) {
		fmt.Fprintln(stderr, "--strict-pp-relaxed is a local measurement switch")
		return exitError
	}
	// Carry CLI settings over the same header-based contract as library/remote callers.
	for i, words := range [][]string{vocabulary.Names, vocabulary.Nouns, vocabulary.Adjectives, vocabulary.PluralNouns, vocabulary.Places, vocabulary.Verbs, vocabulary.Adverbs} {
		if len(words) > 0 {
			argument = []string{"Names", "Nouns", "Adjectives", "Plural nouns", "Places", "Verbs", "Adverbs"}[i] + ": " + strings.Join(words, ", ") + "\n" + argument
		}
	}
	_, _, declarations, _ := validation.ParseDeclarations(argument, validation.Vocabulary{})
	var verdicts []verdict
	if !*prod || *both {
		verdicts = append(verdicts, checkLocalOptions(argument, !*quiet, *mode, *relaxed))
	}
	if *prod || *both {
		remote, err := checkProd(remoteURL, remoteTool, argument, *mode)
		if err != nil {
			fmt.Fprintln(stderr, "english-arg-validator: remote check failed:", err)
			return exitError
		}
		verdicts = append(verdicts, remote)
	}

	for i := range verdicts {
		if *mode != "strict" {
			verdicts[i].Declarations = declarations
		}
		verdicts[i].Verdict = verdictWord(verdicts[i].Valid)
	}
	divergent := len(verdicts) == 2 && !sameVerdict(verdicts[0], verdicts[1])
	if *jsonOut {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		var payload any = verdicts[0]
		if len(verdicts) == 2 {
			payload = map[string]any{"local": verdicts[0], "prod": verdicts[1], "divergent": divergent}
		}
		if err := encoder.Encode(payload); err != nil {
			fmt.Fprintln(stderr, "english-arg-validator:", err)
			return exitError
		}
	} else if *quiet {
		switch {
		case divergent:
			fmt.Fprintln(stdout, "DIVERGENT")
		case verdicts[len(verdicts)-1].Valid:
			fmt.Fprintln(stdout, verdictStatus(verdicts[len(verdicts)-1]))
		default:
			fmt.Fprintln(stdout, verdictNotCertified)
		}
		printDeclarations(stdout, declarations)
		for _, v := range verdicts {
			printLooseReadings(stdout, v)
		}
	} else {
		// The verdict line always comes first, so `head -1` is the verdict.
		for index, v := range verdicts {
			if index > 0 {
				fmt.Fprintln(stdout)
			}
			printVerdict(stdout, v)
			if *paraphrase && v.Mode != "loose" {
				printParaphrases(stdout, v)
			}
		}
		if divergent {
			fmt.Fprintln(stdout, "\nDIVERGENT: local and remote disagree (likely a different catalog or commit).")
		}
		if strings.Contains(argument, "| ") {
			fmt.Fprintln(stdout)
			fmt.Fprintln(stdout, argument)
		}
	}

	switch {
	case divergent:
		return exitDivergent
	case verdicts[len(verdicts)-1].Valid:
		return exitValid
	default:
		return exitInvalid
	}
}

func printParaphrases(w io.Writer, v verdict) {
	if v.Entailment == nil {
		return
	}
	// Remote responses decode to maps; local responses hold typed reports.
	raw, err := json.Marshal(v.Entailment.Details["steps"])
	if err != nil {
		return
	}
	var steps []validation.EntailmentGateStepReport
	if json.Unmarshal(raw, &steps) != nil {
		return
	}
	for _, s := range steps {
		if s.Passed && s.Paraphrase != "" {
			fmt.Fprintf(w, "step %d: %s\n", s.Step, s.Paraphrase)
		}
	}
}

func readInput(path string, stdin io.Reader) (string, error) {
	if path == "" || path == "-" {
		data, err := io.ReadAll(stdin)
		return string(data), err
	}
	data, err := os.ReadFile(path)
	return string(data), err
}

// checkLocal runs syntax validation before checking transparent entailment.
func checkLocal(argument string, wantNotes bool, modes ...string) verdict {
	mode := defaultMode
	if len(modes) > 0 {
		mode = modes[0]
	}
	return checkLocalOptions(argument, wantNotes, mode, false)
}
func checkLocalOptions(argument string, wantNotes bool, mode string, relaxed bool) verdict {
	ctx := context.Background()
	spec := validation.BuiltinSpec(validation.BuiltinNumberedArgumentSyntax)
	spec.Options, _ = json.Marshal(map[string]string{"mode": mode})
	syntax := validation.Validate(ctx, spec, argument)
	result := verdict{
		Mode:     mode,
		Warnings: []validation.GateWarning{},
		Syntax:   check{Passed: syntax.Passed, Message: syntax.Message, Details: syntax.Details},
		Catalog:  validation.EntailmentGateCatalogVersion,
		Backend:  "local",
		Version:  localVersion(),
	}
	result.Declarations, _ = syntax.Details["declarations"].(*validation.DeclarationReport)
	if warnings, ok := syntax.Details["warnings"].([]validation.GateWarning); ok {
		result.Warnings = warnings
	}
	if !syntax.Passed {
		return result
	}
	if parsed, r := validation.ParseScopedNumberedArgumentAllowingNoConclusions(argument); r.Passed && parsed.HasSubproofs() {
		result.Argument = &parsed
	}
	report, entailment := validation.CheckEntailmentGate(argument, validation.EntailmentGateOptions{Mode: mode, StrictNotes: wantNotes, StrictPPRelaxed: relaxed})
	result.Warnings = report.Warnings
	if mode == "loose" {
		attributeSyntaxWarnings(&result)
	}
	result.Entailment = &check{Passed: entailment.Passed, Message: entailment.Message, Details: entailment.Details}
	result.Valid = entailment.Passed
	if !result.Valid {
		result.Inert = inertCitations(argument)
	}
	return result
}

func inertCitations(argument string) []validation.InertCitationReport {
	parsed, parse := validation.ParseScopedNumberedArgumentAllowingNoConclusions(argument)
	if !parse.Passed {
		return nil
	}
	expanded, _, err := validation.ExpandNumberedArgumentBridges(parsed)
	if err != nil {
		return nil
	}
	return validation.NumberedArgumentInertCitations(expanded)
}

// commit is set by install.sh via -ldflags "-X main.commit=...".
var commit string

func localVersion() string {
	if commit != "" {
		return "english-arg-validator@" + commit
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "english-arg-validator@unknown"
	}
	revision, modified := "", false
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			modified = setting.Value == "true"
		}
	}
	if revision == "" {
		if info.Main.Version != "" && info.Main.Version != "(devel)" {
			return "english-arg-validator@" + info.Main.Version
		}
		return "english-arg-validator@unknown (build with go build, not go run)"
	}
	if len(revision) > 7 {
		revision = revision[:7]
	}
	if modified {
		revision += "-dirty"
	}
	return "english-arg-validator@" + revision
}

func checkProd(remoteURL, remoteTool, argument string, modes ...string) (verdict, error) {
	mode := defaultMode
	if len(modes) > 0 {
		mode = modes[0]
	}
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      remoteTool,
			"arguments": map[string]string{"argument": argument, "mode": mode},
		},
	})
	if err != nil {
		return verdict{}, err
	}
	request, err := http.NewRequest(http.MethodPost, remoteURL, bytes.NewReader(body))
	if err != nil {
		return verdict{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")
	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return verdict{}, fmt.Errorf("%w (is the remote validate endpoint reachable?)", err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return verdict{}, err
	}
	if response.StatusCode != http.StatusOK {
		return verdict{}, fmt.Errorf("remote endpoint returned %s: %s", response.Status, strings.TrimSpace(string(raw)))
	}

	var envelope struct {
		Result *struct {
			IsError           bool            `json:"isError"`
			StructuredContent json.RawMessage `json:"structuredContent"`
			Content           []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return verdict{}, fmt.Errorf("unreadable remote response: %w", err)
	}
	if envelope.Error != nil {
		return verdict{}, errors.New(envelope.Error.Message)
	}
	if envelope.Result == nil {
		return verdict{}, errors.New("remote response has no result")
	}
	if envelope.Result.IsError || len(envelope.Result.StructuredContent) == 0 {
		texts := make([]string, 0, len(envelope.Result.Content))
		for _, item := range envelope.Result.Content {
			texts = append(texts, item.Text)
		}
		return verdict{}, fmt.Errorf("remote validate endpoint error: %s (token may lack the required scope)", strings.Join(texts, " "))
	}
	var result verdict
	if err := json.Unmarshal(envelope.Result.StructuredContent, &result); err != nil {
		return verdict{}, fmt.Errorf("unreadable validation result: %w", err)
	}
	result.Backend = "prod"
	result.Version = "remote validate endpoint (live)"
	// An older remote endpoint has legacy semantics and no mode metadata.
	// Do not silently present its verdict as a loose certificate.
	if result.Mode == "" {
		result.Mode = "legacy"
	}
	if mode == "loose" && result.Mode != "loose" {
		return verdict{}, fmt.Errorf("remote endpoint did not confirm loose mode (reported %s)", result.Mode)
	}
	if result.Warnings == nil {
		result.Warnings = []validation.GateWarning{}
	}
	return result, nil
}

func sameVerdict(a, b verdict) bool {
	if a.Valid != b.Valid || a.Syntax.Passed != b.Syntax.Passed || a.Catalog != b.Catalog {
		return false
	}
	return a.Syntax.Message == b.Syntax.Message && entailmentMessage(a) == entailmentMessage(b)
}

func entailmentMessage(v verdict) string {
	if v.Entailment == nil {
		return ""
	}
	return v.Entailment.Message
}

// stepReport is decoded from Details["steps"], which arrives either as typed
// structs (local) or as JSON maps (prod).
type stepReport struct {
	Notes       []validation.StrictNote `json:"notes,omitempty"`
	Step        int                     `json:"step"`
	Depth       int                     `json:"depth,omitempty"`
	Ranges      [][2]int                `json:"ranges,omitempty"`
	Citations   []int                   `json:"citations"`
	Passed      bool                    `json:"passed"`
	Form        string                  `json:"form"`
	NearestForm string                  `json:"nearest_form"`
	Mismatch    string                  `json:"mismatch"`
}

func stepsOf(c *check) []stepReport {
	if c == nil || c.Details["steps"] == nil {
		return nil
	}
	raw, err := json.Marshal(c.Details["steps"])
	if err != nil {
		return nil
	}
	var steps []stepReport
	if json.Unmarshal(raw, &steps) != nil {
		return nil
	}
	return steps
}

func printDeclarations(w io.Writer, d *validation.DeclarationReport) {
	if d == nil {
		return
	}
	fmt.Fprintln(w, d.Summary())
	if len(d.Unused) > 0 {
		fmt.Fprintln(w, "warning: unused declarations: "+strings.Join(d.Unused, ", "))
	}
}

func printVerdict(w io.Writer, v verdict) {
	status := verdictStatus(v)
	fmt.Fprintf(w, "%s  (gate catalog %s; %s %s)\n", status, v.Catalog, v.Backend, v.Version)
	printLooseReadings(w, v)
	printDeclarations(w, v.Declarations)
	if !v.Syntax.Passed {
		fmt.Fprintf(w, "syntax: FAIL: %s\n", v.Syntax.Message)
		return
	}
	fmt.Fprintln(w, "syntax: ok")
	steps := stepsOf(v.Entailment)
	if len(steps) == 0 && v.Entailment != nil {
		fmt.Fprintf(w, "entailment: %s\n", v.Entailment.Message)
		return
	}
	inert := make(map[int]validation.InertCitationReport, len(v.Inert))
	for _, report := range v.Inert {
		inert[report.Step] = report
	}
	for _, step := range steps {
		cites := joinInts(step.Citations)
		for _, r := range step.Ranges {
			if cites != "" {
				cites += ","
			}
			cites += fmt.Sprintf("%d-%d", r[0], r[1])
		}
		if step.Passed {
			fmt.Fprintf(w, "step %d [%s]: ok: %s\n", step.Step, cites, step.Form)
			for _, note := range step.Notes {
				fmt.Fprintf(w, "  note [%s] %s: %s\n", note.ID, note.Name, note.Why)
			}
			continue
		}
		fmt.Fprintf(w, "step %d [%s]: FAIL: nearest form %s: %s\n", step.Step, cites, step.NearestForm, step.Mismatch)
		for _, note := range step.Notes {
			fmt.Fprintf(w, "  note [%s] %s: %s\n", note.ID, note.Name, note.Why)
			for _, example := range note.AlsoRefuses {
				fmt.Fprintf(w, "    also refuses: %s\n", strings.ReplaceAll(example, "\n", " "))
			}
			for _, fix := range note.Fix {
				fmt.Fprintf(w, "    fix: %s\n", fix)
			}
		}
		if report, ok := inert[step.Step]; ok {
			fmt.Fprintf(w, "  hint: %s passes on [%s]; citation(s) [%s] do no work\n",
				report.Form, joinInts(report.UsedCitations), joinInts(report.InertCitations))
		}
	}
}

func joinInts(values []int) string {
	parts := make([]string, len(values))
	for index, value := range values {
		parts[index] = fmt.Sprint(value)
	}
	return strings.Join(parts, ",")
}
