package lexicon

// Nouns with identical singular and plural spellings. The singular and plural
// allowlists overlap (and also include mass nouns), so that overlap alone does
// not establish number. Keep this exceptional spelling knowledge in one place.
var numberInvariantNouns = makeSet("fish\nsheep\ndeer\nseries\nspecies\naircraft\noffspring\nsalmon\ntrout\nmoose\nbison\nswine\ncod\nspacecraft\nhovercraft\nmeans\ncorps\ncrossroads\nbarracks\nheadquarters")

func IsNumberInvariantNoun(word string) bool { return contains(numberInvariantNouns, word) }
