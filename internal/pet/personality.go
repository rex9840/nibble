package pet

import (
	"math"
	"slices"
	"strings"
)

// Traits run from -100 to 100 and start near 0. They grow from what the player
// does from day to day. The weights are game design; only their direction
// follows child development research.
type Traits struct {
	Courage, Mood, Patience, Trust float64
}

// feelings is what one occurrence of an event weighs.
var feelings = map[string]Traits{
	"need met": {Trust: 2, Mood: 3},
	"play":     {Courage: 3},
	"won":      {Patience: 2},
	"pat":      {Trust: 1},
	"pestered": {Mood: -2, Patience: -2, Trust: -1},
	"dropped":  {Trust: -2, Courage: -1},
	"focused":  {Patience: 1.5},
	"nursed":   {Trust: 2},
	"rested":   {Mood: 2},             // a nap you gave, slept to the end
	"left":     {Mood: -2, Trust: -2}, // a need left waiting while you are there
}

// plastic is how much each life stage takes an experience to heart.
var plastic = map[string]float64{"egg": 0, "baby": 1, "child": .8, "teen": .6, "adult": .35, "elder": .2}

const (
	marked   = 30       // how far from 0 a trait must be before the diary notes it
	nearby   = 4 * 3600 // cared for this recently, you count as being there
	waitLong = 2 * 3600 // a need this long unmet is felt
)

// Feel lets an event shape the traits. The first of its kind each of the pet's
// days counts in full, the nth a 1/n share, so clicking cannot farm a trait.
func (p *Pet) Feel(event string) {
	if p.Dead {
		return
	}
	if day := int(p.Age / DayLength); day != p.FeltDay || p.Felt == nil {
		p.FeltDay, p.Felt = day, map[string]int{}
	}
	p.Felt[event]++
	k := plastic[p.StageName()] / float64(p.Felt[event])
	w, t := feelings[event], &p.Traits
	p.shift(&t.Courage, w.Courage*k, "braver", "shyer")
	p.shift(&t.Mood, w.Mood*k, "calmer", "fussier")
	p.shift(&t.Patience, w.Patience*k, "more patient", "more restless")
	p.shift(&t.Trust, w.Trust*k, "more trusting", "warier")
}

func (p *Pet) shift(v *float64, by float64, up, down string) {
	was := *v
	*v = math.Max(-100, math.Min(100, was+by))
	word := ""
	if was < marked && *v >= marked {
		word = up
	} else if was > -marked && *v <= -marked {
		word = down
	}
	// ponytail: noted once per life each way; wavering at the line stays quiet
	if text := "Getting " + word + "."; word != "" && !p.noted(text) {
		p.note("%s", text)
	}
}

func (p *Pet) noted(text string) bool {
	for _, e := range p.Log {
		if e.Text == text {
			return true
		}
	}
	return false
}

// headStart is the small lean each egg's inherited trait gives.
func (p *Pet) headStart() {
	switch p.Trait {
	case "cheery":
		p.Traits.Courage = 10
	case "hearty":
		p.Traits.Mood = 10
	case "tidy":
		p.Traits.Patience = 10
	}
}

// needy is whether something is wanting badly enough to show.
func (p *Pet) needy() bool { return p.Food < 30 || p.Clean < 40 || p.Happy < 30 }

const clear = 12 // how high a trait must be to show on the body

// Looks are what its body shows: the colour of its strongest trait and the
// pattern of the next. With only one clear trait both are that one.
func (p *Pet) Looks() (colour, pattern string) {
	shown := p.shown()
	switch len(shown) {
	case 0:
		return "", ""
	case 1:
		return shown[0], shown[0]
	}
	return shown[0], shown[1]
}

// shown are the clear traits, strongest first. A pet that grew up before traits
// were tracked keeps something of its old form.
func (p *Pet) shown() []string {
	t := p.Traits
	all := []struct {
		name string
		v    float64
	}{{"courage", t.Courage}, {"mood", t.Mood}, {"patience", t.Patience}, {"trust", t.Trust}}
	slices.SortStableFunc(all, func(a, b struct {
		name string
		v    float64
	}) int {
		return int(math.Copysign(1, b.v-a.v))
	})
	out := []string{}
	for _, a := range all {
		if a.v >= clear {
			out = append(out, a.name)
		}
	}
	if len(out) == 0 {
		switch p.Form {
		case "lumen":
			return []string{"courage", "trust"}
		case "moss":
			return []string{"patience", "mood"}
		}
	}
	return out
}

var natures = map[string]string{"courage": "brave", "mood": "calm", "patience": "patient", "trust": "trusting"}

// nature describes it in up to two words.
func (p *Pet) nature() string {
	words := []string{}
	for _, name := range p.shown() {
		if len(words) < 2 {
			words = append(words, natures[name])
		}
	}
	if len(words) == 0 {
		return "all its own"
	}
	return strings.Join(words, ", ")
}

// Lean is which side of a trait shows: 1, -1, or 0 while it is not yet clear.
func Lean(v float64) int {
	switch {
	case v >= clear:
		return 1
	case v <= -clear:
		return -1
	}
	return 0
}

// Inherit lets a new egg start out trusting if its parent was.
func (p *Pet) Inherit(parent *Pet) {
	if Lean(parent.Traits.Trust) > 0 {
		p.Traits.Trust = 10
	}
}
