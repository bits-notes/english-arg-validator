package validation

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
)

//go:embed v48_strict_adverb_exclusions.txt
var strictAdverbExclusionsText string
var strictAdverbExclusions = func() map[string]bool {
	words := map[string]bool{}
	for _, line := range strings.Split(strictAdverbExclusionsText, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			words[line] = true
		}
	}
	return words
}()

// Adjectival stems derived from academic disciplines and institutions. Include
// regular -ly and -ally formation (economic/economical, historic/historical).
var strictDisciplineStems = wordSet("academic legal political historic historical economic scientific mathematical statistical logical philosophical theological religious ecclesiastical clerical papal episcopal rabbinical monastic institutional governmental parliamentary congressional senatorial presidential judicial juridical constitutional statutory administrative bureaucratic municipal federal diplomatic military naval commercial corporate financial fiscal industrial educational pedagogical scholastic scholarly medical clinical surgical anatomical physiological biological botanical zoological ecological genetic neurological psychological psychiatric sociological anthropological archaeological geographical geological astronomical astrophysical chemical physical thermodynamic mechanical electrical electronic technological technical computational algorithmic linguistic grammatical syntactic semantic phonetic literary rhetorical aesthetic artistic musical theatrical cinematic architectural engineering agricultural agronomic demographic epidemiological pharmacological toxicological immunological ontological epistemological metaphysical ethical moral criminological forensic historiographical ethnographic econometric actuarial university college school church state government parliament congress court institution academy science history politics economics law medicine biology physics chemistry sociology psychology anthropology geography geology astronomy theology philosophy mathematics statistics linguistics")

func strictAdverbExcluded(word string) bool {
	if strictAdverbExclusions[word] {
		return true
	}
	if !strings.HasSuffix(word, "ly") {
		return false
	}
	stem := strings.TrimSuffix(word, "ly")
	for _, suffix := range []string{"ological", "ographical", "onomic", "onomical", "ometric", "ometrical", "osophical", "iatric", "iatrical"} {
		if strings.HasSuffix(stem, suffix) {
			return true
		}
	}
	return strictDisciplineStems[stem] || strictDisciplineStems[strings.TrimSuffix(stem, "al")] || strictDisciplineStems[strings.TrimSuffix(stem, "ical")]
}
func (g strictGrammar) adverb(word string) bool {
	if strictManner[word] {
		return true
	}
	for _, declared := range g.vocabulary.Adverbs {
		if word == declared {
			return true
		}
	}
	return false
}
func (g strictGrammar) logAdverb(word string) {
	if os.Getenv("ARGCHECK_LOG_ADVERBS") != "1" || g.adverb(word) {
		return
	}
	if g.unknownAdverbs != nil {
		if g.unknownAdverbs[word] {
			return
		}
		g.unknownAdverbs[word] = true
	}
	fmt.Fprintln(os.Stderr, word)
}
