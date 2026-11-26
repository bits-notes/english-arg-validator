package lexicon

import "strings"

// VerbForms is a bounded morphology lexicon, not a suffix guesser. Unknown
// words have no entry. Rows give base, third-person singular and simple past.
// The vocabulary covers the gate's controlled verb registers and common
// non-copular predicates; invariant past spellings must remain explicit.
type VerbForms struct{ Base, Singular, Past string }

var verbForms = func() map[string]VerbForms {
	m := map[string]VerbForms{}
	for _, row := range strings.Split(strings.TrimSpace(verbFormRows), "\n") {
		w := strings.Fields(row)
		f := VerbForms{w[0], w[1], w[2]}
		m[f.Base] = f
	}
	return m
}()

func LookupVerbForms(base string) (VerbForms, bool) {
	f, ok := verbForms[base]
	return f, ok
}

const verbFormRows = `
admire admires admired
arrive arrives arrived
attack attacks attacked
await awaits awaited
bark barks barked
beat beats beat
believe believes believed
blow blows blew
breathe breathes breathed
bring brings brought
call calls called
carry carries carried
cause causes caused
cite cites cited
close closes closed
consist consists consisted
contain contains contained
contradict contradicts contradicted
crash crashes crashed
crave craves craved
cut cuts cut
dance dances danced
defeat defeats defeated
die dies died
do does did
drink drinks drank
eat eats ate
employ employs employed
entail entails entailed
exceed exceeds exceeded
exist exists existed
fail fails failed
fall falls fell
feed feeds fed
fly flies flew
follow follows followed
fund funds funded
give gives gave
go goes went
greet greets greeted
hand hands handed
have has had
help helps helped
hit hits hit
hurt hurts hurt
imply implies implied
include includes included
jump jumps jumped
kick kicks kicked
kill kills killed
know knows knew
leave leaves left
lend lends lent
let lets let
like likes liked
lobby lobbies lobbied
lose loses lost
love loves loved
make makes made
marry marries married
meet meets met
melt melts melted
offer offers offered
open opens opened
outweigh outweighs outweighed
own owns owned
pay pays paid
precede precedes preceded
produce produces produced
purr purrs purred
put puts put
rain rains rained
read reads read
refute refutes refuted
resemble resembles resembled
respect respects respected
ring rings rang
rise rises rose
run runs ran
say says said
see sees saw
seek seeks sought
sell sells sold
send sends sent
serve serves served
set sets set
shine shines shone
show shows showed
shut shuts shut
sing sings sang
sleep sleeps slept
smile smiles smiled
snow snows snowed
solve solves solved
start starts started
stop stops stopped
strike strikes struck
succeed succeeds succeeded
swim swims swam
take takes took
teach teaches taught
think thinks thought
thrive thrives thrived
touch touches touched
trust trusts trusted
visit visits visited
walk walks walked
want wants wanted
watch watches watched
win wins won
work works worked
worship worships worshipped
write writes wrote
`

// IsVerb recognizes every spelling explicitly registered in the verb table.
func IsVerb(word string) bool { return verbSpellings[word] }

var verbSpellings = func() map[string]bool {
	m := map[string]bool{}
	for _, f := range verbForms {
		m[f.Base] = true
		m[f.Singular] = true
		m[f.Past] = true
	}
	return m
}()
