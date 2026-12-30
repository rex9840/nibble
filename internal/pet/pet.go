// Package pet is Nibble's life simulation. No graphics, no clock: callers pass elapsed time.
package pet

import (
	"fmt"
	"math"
	"strings"
)

const (
	Lifespan  = 7 * 24 * 3600.0 // life-seconds
	FastScale = Lifespan / 600  // whole life in 10 minutes
	step      = 60.0
	ailing    = 24 * 3600.0 // uncared for this long, it falls very ill
	forsaken  = 48 * 3600.0 // and this long, it dies
)

// Stages in order, with the life fraction at which each begins.
var Stages = []struct {
	Name string
	From float64
}{{"egg", 0}, {"baby", 0.001}, {"child", 0.1}, {"teen", 0.3}, {"adult", 0.5}, {"elder", 0.85}}

type Entry struct {
	Age  float64
	Text string
}

type Pet struct {
	Name                                 string // chosen by the player
	Age                                  float64
	Food, Happy, Energy, Clean, Health   float64
	Neglect                              float64 // life-seconds since anyone looked after it
	Stage                                int
	Asleep, Sick, Sulking, Dead          bool
	Form, Trait                          string // Form is only set in older saves
	Traits                               Traits
	Tucked                               bool           // the player put it down for this nap
	Felt                                 map[string]int // events so far on FeltDay
	FeltDay                              int
	Waiting                              float64 // life-seconds a need has gone unmet with you there
	Generation                           int
	FoodSum, HappySum, CleanSum, Samples float64 // care history
	Meals, Games, Sessions               int
	Gentle                               bool // neglect cannot end a life
	NoHat                                bool
	Mute, NoMoods, Plain                 bool // player settings
	NoSurprises                          bool
	Big                                  bool     // larger window and text
	Greeted, Played                      string   // the last special day announced, and played
	Seen                                 []string // collected surprises and special days
	Focusing                             bool     `json:"-"` // needs pause while the player works
	Log                                  []Entry
	LastSeen                             int64 // unix seconds, set by caller
}

func New(generation int, trait string) *Pet {
	p := &Pet{Food: 80, Happy: 80, Energy: 100, Clean: 100, Health: 100, Generation: generation, Trait: trait}
	p.headStart()
	p.note("A speckled egg appeared (generation %d).", generation)
	return p
}

// MaxName keeps the menu title on one line.
const MaxName = 10

// CleanName keeps the characters the built-in font can draw, up to MaxName.
func CleanName(s string) string {
	out := []rune{}
	for _, r := range s {
		if r >= ' ' && r <= '~' && len(out) < MaxName {
			out = append(out, r)
		}
	}
	return string(out)
}

// Called is the pet's name, or Nibble if it has none.
func (p *Pet) Called() string {
	if n := strings.TrimSpace(CleanName(p.Name)); n != "" {
		return n
	}
	return "Nibble"
}

// hats are earned by finished focus sessions; they are never taken away.
var hats = []struct {
	sessions int
	name     string
}{{15, "crown"}, {5, "cap"}, {1, "bow"}}

// Hat is the newest hat earned, unless the player turned hats off.
func (p *Pet) Hat() string {
	for _, h := range hats {
		if !p.NoHat && p.Sessions >= h.sessions {
			return h.name
		}
	}
	return ""
}

func (p *Pet) StageName() string { return Stages[p.Stage].Name }

func (p *Pet) note(format string, a ...any) {
	p.Log = append(p.Log, Entry{p.Age, fmt.Sprintf(format, a...)})
}

// Care is the lifetime average of food, happiness and cleanliness.
func (p *Pet) Care() float64 {
	if p.Samples == 0 {
		return 100
	}
	return (p.FoodSum + p.HappySum + p.CleanSum) / (3 * p.Samples)
}

// Advance ages the pet by dt life-seconds. While away (app closed) nothing can
// end its life: neglect is not counted and old age waits to be watched.
func (p *Pet) Advance(dt float64, away bool) {
	for dt > 0 && !p.Dead {
		s := math.Min(dt, step)
		dt -= s
		p.tick(s, away)
	}
}

func (p *Pet) tick(s float64, away bool) {
	p.Age += s
	if away {
		p.Age = math.Min(p.Age, Lifespan-step) // farewell only happens while watched
	}
	p.grow()
	if p.Focusing && p.Age < Lifespan {
		return
	}
	if p.Stage == 0 {
		return
	}

	h := s / 3600
	rate := func(trait string, hoursToEmpty float64) float64 {
		if p.Trait == trait {
			hoursToEmpty *= 1.4
		}
		if p.Asleep {
			hoursToEmpty *= 3
		}
		return 100 / hoursToEmpty * h
	}
	p.Food = clamp(p.Food - rate("hearty", 12))
	p.Happy = clamp(p.Happy - rate("cheery", 14))
	p.Clean = clamp(p.Clean - rate("tidy", 18))
	if p.Asleep {
		p.Energy = clamp(p.Energy + 100*h) // a nap, not a night: an hour fills it
		if p.Energy >= 100 {
			p.Asleep = false
			p.note("Woke up rested.")
			if p.Tucked {
				p.Tucked = false
				p.Feel("rested")
			}
		}
	} else {
		p.Energy = clamp(p.Energy - 100/16.0*h)
		if p.Energy <= 0 {
			p.Asleep, p.Tucked = true, false
			p.note("Fell asleep on the spot.")
		}
	}

	if p.Food < 15 || p.Clean < 15 || p.Happy < 15 {
		if !away { // nobody can help a closed pet, so it gets no worse
			p.Health = clamp(p.Health - 100/10.0*h)
		}
	} else {
		p.Health = clamp(p.Health + 100/12.0*h)
	}
	p.Health = math.Max(p.Health, 10) // only being forsaken goes lower
	// time away, asleep or focusing never counts against you
	if !away && !p.Asleep && p.Neglect < nearby && p.needy() {
		if p.Waiting += s; p.Waiting >= waitLong {
			p.Waiting = 0
			p.Feel("left")
		}
	} else if !p.needy() {
		p.Waiting = 0
	}
	if !away {
		p.Neglect += s
	}
	if p.Neglect >= ailing {
		p.Health = 10
	}
	dying := !p.Gentle && p.Neglect >= forsaken
	if dying {
		p.Health = 0
	}
	if !p.Sick && p.Health < 40 {
		p.Sick = true
		p.note("Caught the sniffles.")
	} else if p.Sick && p.Health > 70 {
		p.Sick = false
		p.note("Feeling better!")
	}
	if !p.Sulking && p.Happy < 15 {
		p.Sulking = true
		p.note("Threw a tantrum.")
	} else if p.Happy > 40 {
		p.Sulking = false
	}

	p.FoodSum += p.Food * h
	p.HappySum += p.Happy * h
	p.CleanSum += p.Clean * h
	p.Samples += h

	if dying {
		p.die(p.Called() + " faded away, too poorly to go on.")
	} else if p.Age >= Lifespan {
		p.die("After a full life, " + p.Called() + " drifted off among the stars.")
	}
}

func (p *Pet) die(text string) {
	p.Dead, p.Asleep = true, false
	p.note("%s", text)
}

func (p *Pet) grow() {
	for p.Stage+1 < len(Stages) && p.Age >= Stages[p.Stage+1].From*Lifespan {
		p.Stage++
		switch p.StageName() {
		case "baby":
			p.note("Hatched! Hello, %s.", p.Called())
		case "adult":
			p.note("%s grew up, %s.", p.Called(), p.nature())
		default:
			p.note("Now a %s.", p.StageName())
		}
	}
}

// Reward is the treat for a finished focus session.
func (p *Pet) Reward() {
	if p.Dead {
		return
	}
	p.Sessions++
	p.Neglect = 0 // working alongside it is care too
	p.Feel("focused")
	for _, h := range hats {
		if p.Sessions == h.sessions {
			p.note("Earned a %s!", h.name)
		}
	}
	p.Asleep = false
	p.Food, p.Happy, p.Clean = clamp(p.Food+35), clamp(p.Happy+30), clamp(p.Clean+20)
	p.note("Focus session %d done. Treat time!", p.Sessions)
}

// Heir is the trait the next egg inherits: whatever was looked after best.
func (p *Pet) Heir() string {
	switch {
	case p.FoodSum >= p.HappySum && p.FoodSum >= p.CleanSum:
		return "hearty"
	case p.HappySum >= p.CleanSum:
		return "cheery"
	}
	return "tidy"
}

// Do applies a player action and reports whether the pet accepted it.
func (p *Pet) Do(action string) bool {
	if p.Dead || p.Stage == 0 {
		return false
	}
	p.Neglect = 0 // even a refused treat is attention
	if action == "sleep" {
		p.Asleep = !p.Asleep
		p.Tucked = p.Asleep // woken early, the nap does not count
		return true
	}
	if p.Asleep {
		return false
	}
	wanted := false // whether this answers a need
	switch action {
	case "feed":
		if p.Food > 95 {
			return false
		}
		wanted = p.Food < 30
		p.Food = clamp(p.Food + 35)
		if p.Meals++; p.Meals == 1 {
			p.note("First meal. Crumbs everywhere.")
		}
	case "play":
		if p.Energy < 10 {
			return false
		}
		wanted = p.Happy < 30
		p.Feel("play")
		p.Happy, p.Energy, p.Food = clamp(p.Happy+30), clamp(p.Energy-5), clamp(p.Food-5)
		if p.Games++; p.Games == 1 {
			p.note("First game together.")
		}
	case "clean":
		wanted = p.Clean < 40
		p.Clean = 100
	case "medicine":
		if p.Health >= 70 {
			p.Happy = clamp(p.Happy - 5) // yuck
			return false
		}
		p.Health = clamp(p.Health + 40)
		p.Feel("nursed")
	default:
		return false
	}
	if wanted {
		p.Feel("need met")
	}
	return true
}

func clamp(v float64) float64 { return math.Max(0, math.Min(100, v)) }
