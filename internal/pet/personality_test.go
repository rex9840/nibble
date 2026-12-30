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
	if p.Traits != (Traits{Trust: 2, Mood: 3}) {
		t.Fatal("need met:", p.Traits)
	}
	p = grown(1)
	p.Food = 50
	p.Do("feed")
	if p.Traits != (Traits{}) {
		t.Fatal("a snack nobody needed:", p.Traits)
	}
	for event, want := range map[string]Traits{
		"play": {Courage: 3}, "won": {Patience: 2}, "pat": {Trust: 1}, "pestered": {Mood: -2, Patience: -2, Trust: -1},
		"dropped": {Trust: -2, Courage: -1}, "focused": {Patience: 1.5}, "nursed": {Trust: 2},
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
		{Pet{Traits: Traits{Courage: 11}}, "", "", "all its own"},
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

func TestFinishedNapCalms(t *testing.T) {
	p := grown(1)
	p.Energy = 20
	p.Do("sleep")
	p.Advance(3600, false)
	if p.Asleep || p.Traits.Mood != 2 {
		t.Fatal("tucked in and rested:", p.Asleep, p.Traits)
	}
	p = grown(1)
	p.Energy = 0.1 // drops off by itself
	p.Advance(2*3600, false)
	woken := grown(1)
	woken.Energy = 20
	woken.Do("sleep")
	woken.Do("sleep")
	woken.Advance(3600, false)
	if p.Traits.Mood != 0 || woken.Traits.Mood != 0 {
		t.Fatal("no nap was given:", p.Traits, woken.Traits)
	}
}

func TestPesteringWearsPatience(t *testing.T) {
	p := grown(1)
	if p.Feel("pestered"); p.Traits.Patience != -2 {
		t.Fatal(p.Traits)
	}
}

func TestATrustedParentPassesTrustOn(t *testing.T) {
	old, egg, wary := grown(4), New(2, "tidy"), New(2, "tidy")
	old.Traits.Trust = 40
	egg.Inherit(old)
	old.Traits.Trust = 5
	wary.Inherit(old)
	if egg.Traits.Trust != 10 || egg.Traits.Patience != 10 || wary.Traits.Trust != 0 {
		t.Fatal(egg.Traits, wary.Traits)
	}
}

func TestLean(t *testing.T) {
	if Lean(50) != 1 || Lean(-50) != -1 || Lean(0) != 0 {
		t.Fatal("wrong side of the line")
	}
}

// A focus treat wakes it, so the nap you gave did not finish; the next time it
// drops off by itself must not count as that nap.
func TestAnInterruptedNapNeverCounts(t *testing.T) {
	p := grown(1)
	p.Energy = 50
	p.Do("sleep")
	p.Reward()
	p.Energy = 0.1
	p.Advance(2*3600, false)
	if p.Traits.Mood != 0 {
		t.Fatal("credited a nap nobody gave:", p.Traits.Mood)
	}
}

func TestNoSicknessWhileClosed(t *testing.T) {
	p := grown(1)
	p.Food = 5
	p.Advance(20*3600, true)
	if p.Health != 100 || p.Sick {
		t.Fatal("fell sick with nobody able to help:", p.Health)
	}
	p.Advance(3*3600, false)
	if p.Health >= 100 {
		t.Fatal("left hungry while open costs no health")
	}
}

func TestOccasionalCareShows(t *testing.T) {
	if Lean(12) != 1 || Lean(-12) != -1 || Lean(10) != 0 {
		t.Fatal("a trait shows from 12, above the egg's head start of 10")
	}
}

func TestAFocusSessionIsCare(t *testing.T) {
	p := grown(1)
	p.Neglect = 40 * 3600
	p.Reward()
	if p.Neglect != 0 {
		t.Fatal("working with it did not count:", p.Neglect)
	}
}
