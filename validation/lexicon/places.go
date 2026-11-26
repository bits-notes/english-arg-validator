package lexicon

import (
	_ "embed"
	"strings"
)

//go:embed places.txt
var places string

var placeSet = makeSet(places)

//go:embed political-places.txt
var politicalPlaces string

var politicalPlaceSet = makeSet(politicalPlaces)

// IsPoliticalPlace identifies countries and populated places in the pinned data.
func IsPoliticalPlace(name string) bool { return contains(politicalPlaceSet, strings.TrimSpace(name)) }

// IsPlace checks the full name, never a prefix or arbitrary capitalized token.
func IsPlace(name string) bool { return contains(placeSet, strings.TrimSpace(name)) }
