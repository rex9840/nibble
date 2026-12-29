package pet

import "testing"

func grown(stage int) *Pet {
	p := New(1, "")
	p.Stage = stage
	return p
}

func TestActionsShapeTraits(t *testing.T) {
	p := grown(1)
	p.Food = 10 // answering a need
	p.Do("feed")
	if p.Traits != (Traits{Trust: 3, Mood: 2}) {
		t.Fatal("need met:", p.Traits)
	}
	p = grown(1)
	p.Food = 50
	p.Do("feed")
	if p.Traits != (Traits{}) {
		t.Fatal("a snack nobody needed:", p.Traits)
	}
	for event, want := range map[string]Traits{
		"play": {Courage: 3}, "won": {Patience: 2}, "pat": {Trust: 1}, "pestered": {Mood: -2, Trust: -1},
		"dropped": {Trust: -2, Courage: -1}, "focused": {Patience: 3}, "nursed": {Trust: 2},
		"left": {Mood: -2, Trust: -2},
	} {
		p := grown(1)
		if p.Feel(event); p.Traits != want {
			t.Error(event, p.Traits)
		}
	}
}

func TestRepeatsCountLessUntilTomorrow(t *testing.T) {
	p := grown(1)
	p.Feel("play")
	p.Feel("play")
	if p.Traits.Courage != 4.5 {
		t.Fatal(p.Traits.Courage)
	}
	p.Age += DayLength
	p.Feel("play")
	if p.Traits.Courage != 7.5 {
		t.Fatal("new day:", p.Traits.Courage)
	}
}

func TestEarlyYearsWeighMore(t *testing.T) {
	baby, elder, egg := grown(1), grown(5), grown(0)
	baby.Feel("play")
	elder.Feel("play")
	egg.Feel("play")
	if baby.Traits.Courage != 3 || elder.Traits.Courage <= 0 || elder.Traits.Courage >= 1 || egg.Traits.Courage != 0 {
		t.Fatal(baby.Traits.Courage, elder.Traits.Courage, egg.Traits.Courage)
	}
}

func TestTraitsStayInRangeAndAreNoted(t *testing.T) {
	p := grown(1)
	for range 100 {
		p.Feel("play")
		p.Age += DayLength
	}
	if p.Traits.Courage != 100 {
		t.Fatal(p.Traits.Courage)
	}
	n := 0
	for _, e := range p.Log {
		if e.Text == "Getting braver." {
			n++
		}
	}
	if n != 1 {
		t.Fatal("noted", n, "times")
	}
}

func TestEggGivesAHeadStart(t *testing.T) {
	if New(2, "cheery").Traits.Courage != 10 || New(2, "hearty").Traits.Mood != 10 || New(2, "tidy").Traits.Patience != 10 {
		t.Fatal("no head start")
	}
}

func TestLongNeedCountsOnlyWhileYouAreThere(t *testing.T) {
	hungry := func() *Pet {
		p := grown(1)
		p.Food = 5
		return p
	}
	p := hungry()
	p.Advance(3*3600, false)
	if p.Traits.Trust >= 0 {
		t.Fatal("left hungry while you were there:", p.Traits)
	}
	for name, p := range map[string]*Pet{"closed": hungry(), "focus": hungry(), "gone": hungry()} {
		p.Focusing = name == "focus"
		if name == "gone" {
			p.Neglect = 5 * 3600
		}
		p.Advance(3*3600, name == "closed")
		if p.Traits != (Traits{}) {
			t.Error("counted against you:", name, p.Traits)
		}
	}
}

func TestColourAndPatternFollowTraits(t *testing.T) {
	for _, c := range []struct {
		p                      Pet
		colour, pattern, words string
	}{
		{Pet{}, "", "", "all its own"},
		{Pet{Traits: Traits{Courage: 19}}, "", "", "all its own"},
		{Pet{Traits: Traits{Courage: 40}}, "courage", "courage", "brave"},
		{Pet{Traits: Traits{Courage: 25, Trust: 50}}, "trust", "courage", "trusting, brave"},
		{Pet{Traits: Traits{Mood: -80, Patience: 30}}, "patience", "patience", "patient"},
		{Pet{Form: "lumen"}, "courage", "trust", "brave, trusting"}, // grown before traits
		{Pet{Form: "moss"}, "patience", "mood", "patient, calm"},
		{Pet{Form: "grump"}, "", "", "all its own"},
	} {
		colour, pattern := c.p.Looks()
		if colour != c.colour || pattern != c.pattern || c.p.nature() != c.words {
			t.Errorf("%+v %q: %q %q %q", c.p.Traits, c.p.Form, colour, pattern, c.p.nature())
		}
	}
}
