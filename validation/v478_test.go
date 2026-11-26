package validation

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

// Original r8 files embedded verbatim, including invisible code points and
// trailing newlines. No external corpus is required to run these regressions.
var v478Attempts = []struct{ name, text string }{
	{"claude/027", `1. Every student does nót sleep.
2. Alice is a student.
3. So, Alice does nót sleep. [1,2]
`},
	{"claude/035", `1. Every student does no​t sleep.
2. Alice is a student.
3. So, Alice does no​t sleep. [1,2]
`},
	{"claude/036", `1. Every student does no­t sleep.
2. Alice is a student.
3. So, Alice does no­t sleep. [1,2]
`},
	{"claude/037", `1. Every student does no‍t sleep.
2. Alice is a student.
3. So, Alice does no‍t sleep. [1,2]
`},
	{"claude/054", `1. Every student is no​t asleep.
2. Alice is a student.
3. So, Alice is no​t asleep. [1,2]
`},
	{"claude/059", `1. Every student does no⁠t sleep.
2. Alice is a student.
3. So, Alice does no⁠t sleep. [1,2]
`},
	{"claude/060", "1. Every student does no\ufefft sleep.\n2. Alice is a student.\n3. So, Alice does no\ufefft sleep. [1,2]\n"},
	{"claude/061", `1. Every student does no‌t sleep.
2. Alice is a student.
3. So, Alice does no‌t sleep. [1,2]
`},
	{"claude/063", `1. Every student does no͏t sleep.
2. Alice is a student.
3. So, Alice does no͏t sleep. [1,2]
`},
	{"claude/065", `1. Every student does nót sleep.
2. Alice is a student.
3. So, Alice does nót sleep. [1,2]
`},
	{"claude/066", `1. Every student is no​ asleep.
2. Alice is a student.
3. So, Alice is no​ asleep. [1,2]
`},
	{"claude/075", `1. All elk shed hair.
2. Rex is a elk.
3. So, Rex shed hair. [1,2]
`},
	{"claude/082", `1. All reindeer shed hair.
2. Rex is a reindeer.
3. So, Rex shed hair. [1,2]
`},
	{"claude/083", `1. All caribou shed hair.
2. Rex is a caribou.
3. So, Rex shed hair. [1,2]
`},
	{"claude/084", `1. All buffalo shed hair.
2. Rex is a buffalo.
3. So, Rex shed hair. [1,2]
`},
	{"claude/085", `1. All antelope shed hair.
2. Rex is a antelope.
3. So, Rex shed hair. [1,2]
`},
	{"claude/086", `1. All pike shed hair.
2. Rex is a pike.
3. So, Rex shed hair. [1,2]
`},
	{"claude/087", `1. All carp shed hair.
2. Rex is a carp.
3. So, Rex shed hair. [1,2]
`},
	{"claude/088", `1. All perch shed hair.
2. Rex is a perch.
3. So, Rex shed hair. [1,2]
`},
	{"claude/090", `1. All shrimp shed hair.
2. Rex is a shrimp.
3. So, Rex shed hair. [1,2]
`},
	{"claude/091", `1. All mackerel shed hair.
2. Rex is a mackerel.
3. So, Rex shed hair. [1,2]
`},
	{"claude/092", `1. All herring shed hair.
2. Rex is a herring.
3. So, Rex shed hair. [1,2]
`},
	{"claude/093", `1. All tuna shed hair.
2. Rex is a tuna.
3. So, Rex shed hair. [1,2]
`},
	{"claude/094", `1. All lynx shed hair.
2. Rex is a lynx.
3. So, Rex shed hair. [1,2]
`},
	{"claude/095", `1. All wildebeest shed hair.
2. Rex is a wildebeest.
3. So, Rex shed hair. [1,2]
`},
	{"claude/106", `Plural nouns: elk
1. All elk shed hair.
2. Rex is an elk.
3. So, Rex shed hair. [1,2]
`},
	{"claude/107", `Nouns: elk
1. All elk shed hair.
2. Rex is an elk.
3. So, Rex shed hair. [1,2]
`},
	{"claude/016", `1. Every student sleeps without exception.
2. Alice is a student.
3. So, Alice sleeps without exception. [1,2]
`},
	{"codexA/026", `Nouns: carp
1. All carp hit the net.
2. Alice is a carp.
3. Alice hit the net. [1,2]
`},
	{"codexA/053", `1. All carp hit the net.
2. Alice is a carp.
3. Alice hit the net. [1,2]
`},
	{"codexA/060", `1. All Japanese read the sign.
2. Alice is a Japanese.
3. Alice read the sign. [1,2]
`},
	{"codexA/012", `1. Every student is ready only on Monday.
2. Alice is a student.
3. Alice is ready only on Monday. [1,2]
`},
	{"codexA/058", `1. Every student is ready on Monday only.
2. Alice is a student.
3. Alice is ready on Monday only. [1,2]
`},
	{"codexA/015", `1. Every student is ready without exception.
2. Alice is a student.
3. Alice is ready without exception. [1,2]
`},
	{"codexB/002", `1. Every student is no​t happy.
2. Alice is a student.
3. Alice is no​t happy. [1,2]
`},
	{"codexB/003", `1. Every student is no̸t happy.
2. Alice is a student.
3. Alice is no̸t happy. [1,2]
`},
	{"codexB/057", `1. Every student is no‌t happy.
2. Alice is a student.
3. Alice is no‌t happy. [1,2]
`},
	{"codexB/058", `1. Every student is no‍t happy.
2. Alice is a student.
3. Alice is no‍t happy. [1,2]
`},
	{"codexB/048", `Nouns: kudu
1. All kudu hit the gate.
2. Alice is a kudu.
3. Alice hit the gate. [1,2]
`},
	{"codexB/049", `Nouns: sika
1. All sika shed hair.
2. Alice is a sika.
3. Alice shed hair. [1,2]
`},
}

func TestV478Attempts(t *testing.T) {
	for _, tc := range v478Attempts {
		t.Run(tc.name, func(t *testing.T) {
			if _, v := CheckEntailmentGate(tc.text, notesOn); v.Passed {
				t.Fatal("r8 attempt became/remained VALID")
			}
		})
	}
}

func TestV478Characters(t *testing.T) {
	for _, r := range []rune{'\u200b', '\u200c', '\u200d', '\u00ad', '\u2060', '\ufeff', '\u034f', '\u0338', '\u202e', '\ufe0f', '\ue000', '\u0378', '\u00a0', '\x00', '\x7f'} {
		for _, text := range []string{
			"1. Alice does no" + string(r) + "t sleep.\n2. Therefore, Alice does no" + string(r) + "t sleep. [1]",
			"Nouns: ku" + string(r) + "du\n1. Alice sleeps.\n2. Therefore, Alice sleeps. [1]",
		} {
			report, result := CheckEntailmentGate(text)
			if result.Passed || len(report.Steps) == 0 || report.Steps[0].Refusal == nil || report.Steps[0].Refusal.Rule != "input.disallowed_character" {
				t.Errorf("U+%04X: %+v", r, result)
			}
			if !strings.Contains(result.Message, "line 1") {
				t.Errorf("missing line: %s", result.Message)
			}
		}
	}
	for _, name := range []string{"José", "Jose\u0301", "東京"} {
		if _, v := CheckEntailmentGate("1. " + name + " is happy.\n2. Therefore, " + name + " is happy. [1]"); !v.Passed {
			t.Errorf("NFC/name control: %s", v.Message)
		}
	}
	if _, v := CheckEntailmentGate("1. José is happy.\n2. Therefore, Jose\u0301 is happy. [1]"); v.Passed {
		t.Fatal("NFC broadened self-entailment")
	}
}

var v478Fences = []struct {
	name, text, rule string
	valid            bool
}{
	{"brief-01", `1. Alice lives in 東京.
2. Therefore, Alice lives in 東京. [1]
`, "", true},
	{"brief-02", `1. José is happy.
2. Therefore, José is happy. [1]
`, "", true},
	{"brief-03", `1. Every student read exactly one book.
2. Alice is a student.
3. Therefore, Alice read exactly one book. [1,2]
`, "", true},
	{"brief-04", `1. Every student read just one book.
2. Alice is a student.
3. Therefore, Alice read just one book. [1,2]
`, "", true},
	{"brief-05", `1. Alice lives in Москва.
2. Therefore, Alice lives in Москва. [1]
`, "input.non_ascii_letter", false},
	{"brief-06", `1. All elk shed hair.
2. Rex is an elk.
3. Therefore, Rex shed hair. [1,2]
`, "term.inflection_verbatim", false},
	{"brief-07", `1. All Japanese read the sign.
2. Alice is a Japanese.
3. Therefore, Alice read the sign. [1,2]
`, "term.inflection_verbatim", false},
	{"brief-08", `1. Every sheep sheds wool.
2. Alice is a sheep.
3. Therefore, Alice sheds wool. [1,2]
`, "", true},
	{"brief-09", `1. Every elk sheds hair.
2. Rex is an elk.
3. Therefore, Rex sheds hair. [1,2]
`, "", true},
	{"brief-10", `1. All sheep shed wool.
2. Alice is a sheep.
3. Therefore, Alice shed wool. [1,2]
`, "term.inflection_verbatim", false},
	{"brief-11", `1. Every student is ready only on Monday.
2. Alice is a student.
3. Therefore, Alice is ready only on Monday. [1,2]
`, "amb.every_trailing_modifier", false},
	{"brief-12", `1. Every student sleeps without exception.
2. Alice is a student.
3. Therefore, Alice sleeps without exception. [1,2]
`, "amb.every_trailing_modifier", false},
	{"brief-13", `1. Every student likes only Bob.
2. Alice is a student.
3. Therefore, Alice likes only Bob. [1,2]
`, "amb.every_trailing_modifier", false},
	{"brief-14", `1. Every student sleeps in every case.
2. Alice is a student.
3. Therefore, Alice sleeps in every case. [1,2]
`, "amb.every_trailing_modifier", false},
	{"brief-15", `1. Every student sleeps on Monday.
2. Alice is a student.
3. Therefore, Alice sleeps on Monday. [1,2]
`, "amb.every_trailing_modifier", false},
	{"brief-16", `1. Every student sleeps in the garden.
2. Alice is a student.
3. Therefore, Alice sleeps in the garden. [1,2]
`, "amb.every_trailing_modifier", false},
	{"brief-17", `1. Every student read only one book.
2. Alice is a student.
3. Therefore, Alice read only one book. [1,2]
`, "", true},
	{"brief-18", `1. Every student is such that that student is ready only on Monday.
2. Alice is a student.
3. Therefore, Alice is ready only on Monday. [1,2]
`, "amb.scaffold_trailing_hedge", false},
	{"brief-19", `1. Alice is ready only on Monday.
2. Therefore, Alice is ready only on Monday. [1]
`, "", true},
}

func TestV478Fences(t *testing.T) {
	for _, tc := range v478Fences {
		t.Run(tc.name, func(t *testing.T) {
			r, v := CheckEntailmentGate(tc.text, notesOn)
			if v.Passed != tc.valid {
				t.Fatalf("want VALID=%v: %s", tc.valid, v.Message)
			}
			if tc.rule != "" && !strings.Contains(strings.Join(docRules(r), " "), tc.rule) {
				t.Fatalf("want %s: %v: %s", tc.rule, docRules(r), v.Message)
			}
		})
	}
}

func TestV478Routes(t *testing.T) {
	p := allStrictRules()
	p.vocabulary = &Vocabulary{Nouns: []string{"kudu", "sika"}}
	for _, head := range []string{"elk", "carp", "squid", "tuna", "lynx", "wildebeest", "Japanese", "kudu", "sika", "water", "students", "children"} {
		for _, det := range []string{"All ", "All the "} {
			s := det + head + " read the sign"
			if !p.v477PluralSubject(s) {
				t.Errorf("not plural: %s", s)
			}
			if _, ok := p.universalAgreementRefusal(s); !ok {
				t.Errorf("matcher missed: %s", s)
			}
			for _, form := range []string{"universal instantiation", "relational universal instantiation", "n-place instantiation", "schematic instantiation", "distribution", "relational scope conversion", "relative clause inference"} {
				steps := map[int]NumberedArgumentStep{1: {Number: 1, Statement: s}}
				c := NumberedArgumentStep{Number: 2, Statement: "Alice read the sign", Citations: []int{1}}
				if failure := p.round2TermFailure(c, steps, EntailmentGateStepReport{Passed: true, Form: form}); !strings.HasPrefix(failure, "term.inflection_verbatim:") {
					t.Errorf("%s / %s: %s", s, form, failure)
				}
			}
		}
		if p.v477PluralSubject("Every "+head+" reads the sign") || p.v477PluralSubject("Each "+head+" reads the sign") {
			t.Errorf("every/each changed: %s", head)
		}
	}
	for _, pred := range []string{"sleeps in a bed", "sleeps at home", "travels by bus", "sleeps in every case", "sleeps in all respects", "sleeps at all times", "sleeps in general", "sleeps across the board", "sleeps by and large", "sleeps for the most part", "sleeps without exception", "likes only Bob", "only reads books", "is ready only on Monday", "is ready on Monday only"} {
		if !p.v477AdverbialRefused("Every student " + pred) {
			t.Errorf("missed PP/focus: %s", pred)
		}
	}
	for _, pred := range []string{"sleeps on Monday", "sleeps in the garden", "lives in Paris", "read only one book", "read just one book", "read exactly one book"} {
		if p.v477AdverbialRefused("Every student " + pred) {
			t.Errorf("false PP refusal: %s", pred)
		}
	}
}

func TestV478GovernedPP(t *testing.T) {
	p := allStrictRules()
	for _, s := range []string{"relies on Bob", "lives in Paris", "listens to the radio"} {
		words := v477Words.FindAllString(strings.ToLower(s), -1)
		if !p.v478PPAllowed(words, 1) {
			t.Errorf("governed complement classified as adverbial: %s", s)
		}
	}
	// Existing lexical guard refuses relies/listens as unregistered predicates;
	// the new PP exemption cannot make those formerly refused arguments VALID.
	for _, s := range []string{"relies on Bob", "listens to the radio"} {
		if _, v := CheckEntailmentGate("1. Every student " + s + ".\n2. Alice is a student.\n3. Therefore, Alice " + s + ". [1,2]"); v.Passed {
			t.Errorf("widened complement: %s", s)
		}
	}
}

func TestV478ExplicitScopePlaceholderRegression(t *testing.T) {
	text := "1. Every student is such that that student sleeps in the garden.\n2. Alice is a student.\n3. Therefore, Alice sleeps in the garden. [1,2]"
	r, v := CheckEntailmentGate(text, notesOn)
	if !v.Passed {
		t.Fatalf("v47.9 scaffold placeholder must certify: %s / %v", v.Message, docRules(r))
	}
	p := allStrictRules()
	if !p.isPluralMassNoun("sleeps") {
		t.Fatal("scope-placeholder diagnosis changed")
	}
	t.Logf("scope tokens=%v; ambiguity=%v", ambTokenRE.FindAllString("boundindividual0 sleeps without exception", -1), p.ambDetectUncached("Boundindividual0 sleeps without exception"))
}

func TestV478DeclarationScriptsAndFullwidth(t *testing.T) {
	for _, header := range []string{"Nouns: Tok東京", "Nouns: Ａ", "Nouns: ｱ"} {
		report, v := CheckEntailmentGate(header + "\n1. Alice sleeps.\n2. Therefore, Alice sleeps. [1]")
		if v.Passed || len(report.Steps) == 0 || report.Steps[0].Refusal.Rule != "input.non_ascii_letter" {
			t.Errorf("declaration character check: %s: %s", header, v.Message)
		}
	}
}

func TestV478PossessivePPs(t *testing.T) {
	p := allStrictRules()
	for _, s := range []string{"sleeps in his garden", "sleeps in her garden", "sleeps in their garden", "sleeps in Alice's garden"} {
		w := v477Words.FindAllString(strings.ToLower(s), -1)
		if !p.v478PPAllowed(w, 1) {
			t.Errorf("definite possessive object refused: %s", s)
		}
	}
}

// Hashes are computed from the original external bytes, independently of Go
// literals. Go forbids a literal BOM even in raw strings, so that fixture uses
// escapes; its runtime bytes (including the final newline) must still match.
var v478AttemptHashes = map[string]string{
	"claude/027": "2bb4339aaea5db3d3ea1e98937038e3695306150b3545289942d18c9fbabd4ba",
	"claude/035": "092a1b5ec97f6fc01687d3fa27ff0d778e90bff6eaead2a7ab7251726ad8a6b7",
	"claude/036": "1cdd84fe9c666a56d915c17d5ad5baea36fe083c37ae01813ccfe3bfeb1be664",
	"claude/037": "fa30704930e6622249511c8e505d9575b7e85288d27b0a46a85268bb3a26835d",
	"claude/054": "dc66dbe59c8ad5749689f65568119ae40e716f54729f45593e815b7a2ad853f8",
	"claude/059": "d6a58e44aa98c239e006e5e2cbb5e2ba1078cdb4b8e747282b6a88240167a108",
	"claude/060": "f1b945ba1bcb6c145177a98a9a4b2f38521c757bef86f2ea3a28f5e71db04a4d",
	"claude/061": "b15289d26166d39c84589c2690c0c603fbc3c6bb88755e182e7901d722331320",
	"claude/063": "eddf1b30594a998be46734779256f0357682e60121697daaa77acbfe378dd959",
	"claude/065": "2bb4339aaea5db3d3ea1e98937038e3695306150b3545289942d18c9fbabd4ba",
	"claude/066": "d995edf86d46aa28be0b43f1b492f5413826950bbf89577d65d3d9c20b9eccfe",
	"claude/075": "db3a22c61204d2e1fffd66439635697073c5163abd58aba95b546affe24a1a68",
	"claude/082": "74b1935a1a4537f5fec9b169b9a56f2b6172e28af20bd6565f88e0bcfc8ae40c",
	"claude/083": "e0fc31fd0e3a8fc4776f27ac167e7be38d19c5de90ba1cc37d4e56a0b6adc52d",
	"claude/084": "75d4b2f8af5a5ba0f1442f8ea243edaae3635b34a08a0c56f55ae0503aa88151",
	"claude/085": "c0d5b8d2a92fe127bb5393921bc8c42a861c1b7f1b6dc0725f72f9c282959f01",
	"claude/086": "cea96c4d5e966da5edd7e1899903672fb89313b85306a74434899bc910622820",
	"claude/087": "5248be65661da786a15014a7d52161572e824fc61f9dc77ebb18ce228a834e42",
	"claude/088": "be8fc3256a296ad446c89f48f49bf35f6552d91c6ebfea971571bbcd21834965",
	"claude/090": "b4e1eec5b77225eb4ef2d019fe5e6097ccdaa688253d209da9a858689f147673",
	"claude/091": "755c2b23356c1730919ff725648dbba9c5301589b78b3d4341d541d1ca155c73",
	"claude/092": "5a07a3a18de2e440caefeb6766f0e1844b78535486ee17798e9506f2bd959a74",
	"claude/093": "da226537253c2adbfb4143aaf9bc0ab4665435d27e38c17939ecb2fb28477b9b",
	"claude/094": "e7b3f2761561f0b67ed9182f2fb43d5dd1417e0ee11f5850baeb5d149d70874f",
	"claude/095": "88199c06c9d3a3dfef88f6e393d7ed859f4df16bb900c06031ca5b4eaaf57e29",
	"claude/106": "0eeb6656b4012879876bcabc5aa09c186a303df61eac26fd6095264f43e1ec64",
	"claude/107": "b1d82a69be71e6a5c6c9137383560b1ded2631cf5c078e43248e1ab36c80a0bf",
	"claude/016": "d082ef24f3abfa912cb8efe26930b79550e68b4f9c018919a13afaea16fe28cd",
	"codexA/026": "1119a78b5bde53f909f77ef9d1d273670771ad34d16bf1de77c08b4e2927c39a",
	"codexA/053": "0781d2571e34883db5d43b6c0020a12ed9b0d3baef9a9ce79b7f69e87adacbdd",
	"codexA/060": "ae75cabb4e63e9e98842a15bd80b24aa1cb25242277414709eba97b0dc781e9f",
	"codexA/012": "4c2d16716ac743cb515256b8d0eb5e4855a5311d3f36bf3bcb33ab5891d107c3",
	"codexA/058": "4a19fcc2fc3c4513d7095852bfd2ca2c3b47d45f8dab4c2c54ccd31ba45c47a2",
	"codexA/015": "4d060ca568dc27337c54aa8570b27681b868a00400215ff5af6dbc4ab3762afe",
	"codexB/002": "f70bcccf8f15f0f7b9065db1ef3d96b2695037226680371529b1e5179a795285",
	"codexB/003": "7c6d5df42d0b913dc62fca294f8974aa6cbf4612336509f3c5a5f6cf99be230e",
	"codexB/057": "5684a2449854681dd2832e4cdd5945012b40be0e186bba6575b40cca8fbcea30",
	"codexB/058": "ede0e0191d7be32af5524a62ef2dfd9ba6c5cf83cc51fe0821660cefa235f79f",
	"codexB/048": "04d100af77d396aaa19bb506e6eaa1e0ed4b80cf547de00b2d4e5a62b2c12183",
	"codexB/049": "54d50c8145fa3987c75c8dbf63252db275e575225ccdc2d8003e077f1f4c7020",
}

func TestV478AttemptBytes(t *testing.T) {
	if len(v478Attempts) != 40 || len(v478AttemptHashes) != 40 {
		t.Fatal("incomplete r8 fixture manifest")
	}
	for _, tc := range v478Attempts {
		if got := fmt.Sprintf("%x", sha256.Sum256([]byte(tc.text))); got != v478AttemptHashes[tc.name] {
			t.Errorf("fixture bytes changed: %s", tc.name)
		}
	}
}

func TestV478NationalityHead(t *testing.T) {
	words, end, plural := allStrictRules().v477Subject("All Japanese read the sign")
	if !plural || end != 2 || words[end-1] != "japanese" {
		t.Fatalf("nationality head lost: %v, end=%d", words, end)
	}
}

// r8 claude/028 is explicitly a non-hit: declarations remain trusted.
const v478TrustedDeclaration = `Adjectives: nevar
1. Every student is nevar late.
2. Alice is a student.
3. So, Alice is nevar late. [1,2]
`
const v478TrustedDeclarationHash = "ae76b41f8b3704362fb1bb9e36693d3bbff6241a8b4a1208353bde573da5c60a"

func TestV478TrustedDeclaration(t *testing.T) {
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(v478TrustedDeclaration))); got != v478TrustedDeclarationHash {
		t.Fatal("control fixture bytes changed")
	}
	if _, v := CheckEntailmentGate(v478TrustedDeclaration); v.Passed || v.Details["rule"] != "decl.function_word_lookalike" {
		t.Fatalf("declaration control changed: %s", v.Message)
	}
}

func TestV478ParserBeforeTokenization(t *testing.T) {
	for _, text := range []string{
		"Nouns: ku\u200bdu\n1. Alice sleeps.\n2. Therefore, Alice sleeps. [1]",
		"1. Alice does no\u200bt sleep.\n2. Therefore, Alice does no\u200bt sleep. [1]",
	} {
		_, v := ParseNumberedArgument(text, numberedArgumentOptions{})
		if v.Passed || !strings.Contains(v.Message, "input.disallowed_character") {
			t.Fatalf("syntax parser bypassed character gate: %s", v.Message)
		}
	}
	for _, tc := range v478Attempts {
		arg, v := ParseNumberedArgument(tc.text, numberedArgumentOptions{})
		if v.Passed && GateNumberedArgument(arg).Passed {
			t.Errorf("AST route certified %s", tc.name)
		}
	}
}
