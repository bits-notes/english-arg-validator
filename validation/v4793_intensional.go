package validation

import (
	"regexp"
	"strings"
)

// One tag source. @a and @c retain the historical atom/grammar views, so
// adding an intensional tag cannot change an ambiguous parse into a unique
// accepted conversion. Every entry blocks co-reference transport regardless
// of these representation flags. No second opaque vocabulary is maintained.
const v4793IntensionalEntries = `
believe@c believes@ac believed@c believing think@c thinks@c thought@c thinking know@c knows@c knew@c known@c knowing
suspect@c suspects@c suspected@c suspecting@c expect@c expects@c expected@c expecting want@c wants@ac wanted@c wanting
need needs@a needed needing seek@c seeks@ac sought@c seeking await awaits awaited awaiting fear@c fears@ac feared@c fearing
hope@c hopes@c hoped@c hoping imagine@c imagines@ac imagined@c imagining dream@ac dreams@ac dreamed@ac dreamt dreaming@ac
consider considers considered considering
mention mentions mentioned mentioning cite cites cited citing name names named@ac naming call calls called@ac calling
nickname nicknames nicknamed nicknaming refer refers referred referring describe describes described describing
depict depicts depicted depicting portray portrays portrayed portraying quote quotes quoted quoting
rumor rumors rumored rumoring rumour rumours rumoured rumouring report reports reported reporting
allege alleges alleged alleging famous renowned notorious well-known celebrate celebrates celebrated celebrating infamous repute reputes reputed reputing
topic topics subject subjects object objects target targets focus focuses foci theme themes centre centres center centers
pretend@ac pretends@ac pretended@ac pretending@ac worship worships@a worshipped worshiped worshipping worshiping
wish@c wishes@c wished@c wishing doubt@c doubts@c doubted@c doubting doubtable indubitable undoubted suppose@c supposes@c supposed@c supposing
say@c says@c said@c saying claim@c claims@c claimed@c claiming assert@c asserts@c asserted@c asserting deny@c denies@c denied@c denying
intend@c intends@c intended@c intending realize@c realizes@c realized@c realizing recognize@c recognizes@c recognized@c recognizing
notice@c notices@c noticed@c noticing learn@c learns@c learned@c learnt learning wonder@c wonders@c wondered@c wondering
prefer@c prefers@c preferred@c preferring necessarily@c possibly@c necessary@c possible@c might@c may@c could@c would@c should@c must@c can@c
exist@c exists@c existed@c existing existence@c real@c fictional@c imaginary@c allegedly@ac supposedly@ac reportedly@ac
pursued coveted craved
popular familiar admired esteemed respected recommended
celebrity celebrities legend legends secret secrets mystery mysteries icon icons star stars myth myths enigma enigmas
authority authorities expert experts figure figures personality personalities
desired anticipated requested promised hunted hunt hunts hunting discuss discusses discussed discussing favorite favourite
`

// Each phrase has a full tag and, where necessary, its historical atom shape.
// Ordinary uses of look/search/take/regard/talk are not tagged by their verb alone.
var v4793IntensionalPhrases = []struct{ tag, atom string }{
	{`household\s+names?`, ""},
	{`look(?:s|ed|ing)?\s+for`, `is looking for|looks for`},
	{`search(?:es|ed|ing)?\s+for`, `is searching for`},
	{`hopes\s+for`, `hopes for`},
	{`long(?:s|ed|ing)?\s+for`, ""},
	{`known\s+as`, `known as`},
	{`(?:take|takes|took|taken|taking)(?:\s+[\pL'’]+)*\s+to\s+be`, ""},
	{`regard(?:s|ed|ing)?(?:\s+[\pL'’]+)*\s+as`, ""},
	{`(?:worry|worries|worried|worrying|talk|talks|talked|talking)\s+about`, ""},
	{`on\s+[\pL]+['’]s\s+mind`, ""},
	{`in\s+[\pL]+['’]s\s+thoughts`, ""},
}

var v4793Tags = func() struct {
	words                map[string]bool
	all, atomic, grammar *regexp.Regexp
} { words := map[string]bool{}; var all, atomic []string; grammar := []string{`that|whether`}; for _, entry := range strings.Fields(v4793IntensionalEntries) {
	word, flags, _ := strings.Cut(entry, "@")
	words[word] = true
	pattern := regexp.QuoteMeta(word)
	all = append(all, pattern)
	if strings.Contains(flags, "a") {
		atomic = append(atomic, pattern)
	}
	if strings.Contains(flags, "c") {
		grammar = append(grammar, pattern)
	}
}; for _, phrase := range v4793IntensionalPhrases {
	all = append(all, phrase.tag)
	if phrase.atom != "" {
		atomic = append(atomic, phrase.atom)
	}
}; compile := func(parts []string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)\b(?:` + strings.Join(parts, "|") + `)\b`)
}; return struct {
	words                map[string]bool
	all, atomic, grammar *regexp.Regexp
}{words, compile(all), compile(atomic), compile(grammar)} }()

var v4793IntensionalWords = v4793Tags.words
var v4793IntensionalRE = v4793Tags.all

// "That" and "whether" are legacy clause boundaries, not intensional tags.
var opaqueContextWords = regexp.MustCompile(v4793IntensionalRE.String() + `|(?i)\b(?:that|whether)\b`)
var identityOpaqueExtra = v4793Tags.atomic
var v4793LegacyContextWords = v4793Tags.grammar
