package app

import (
	"testing"

	"nibble/internal/art"
	"nibble/internal/pet"
)

func leaning(t pet.Traits) *game {
	g := &game{p: pet.New(1, ""), w: smallW, h: smallH, frame: 100}
	g.p.Mute, g.p.Stage, g.p.NoSurprises, g.p.Traits = true, 4, true, t
	return g
}

func TestPatienceAndCourageShapeAsking(t *testing.T) {
	plain := leaning(pet.Traits{})
	restless, patient := leaning(pet.Traits{Patience: -30}), leaning(pet.Traits{Patience: 30})
	if !(restless.boredIn() < plain.boredIn() && plain.boredIn() < patient.boredIn()) {
		t.Fatal(restless.boredIn(), plain.boredIn(), patient.boredIn())
	}
	shy, bold := leaning(pet.Traits{Courage: -30}), leaning(pet.Traits{Courage: 30})
	if shy.steps() != 0 || plain.steps() != stepFor || bold.steps() != 2*stepFor {
		t.Fatal(shy.steps(), plain.steps(), bold.steps())
	}
}

// pats clicks it n times in a row and reports whether it had had enough.
func pats(g *game, n int) bool {
	for range n {
		g.pat()
		g.frame++
	}
	return g.action == "pout"
}

func TestMoodSetsHowMuchPattingItTakes(t *testing.T) {
	for name, c := range map[string]struct {
		mood   float64
		enough int
	}{"fussy": {-30, 4}, "plain": {0, 7}, "calm": {30, 10}} {
		if pats(leaning(pet.Traits{Mood: c.mood}), c.enough-1) || !pats(leaning(pet.Traits{Mood: c.mood}), c.enough) {
			t.Error(name, "should pout at pat", c.enough)
		}
	}
}

func TestAWaryPetFlinchesAtFirst(t *testing.T) {
	flinched := func(g *game) bool { g.pat(); return g.action == "no" }
	g := leaning(pet.Traits{Trust: -30})
	if !flinched(g) || g.scene == "" || len(art.Scenes("no", "adult")) == 0 {
		t.Fatal("did not flinch")
	}
	g.frame++
	if flinched(g) {
		t.Fatal("still flinching at the second pat")
	}
	if flinched(leaning(pet.Traits{})) {
		t.Fatal("an ordinary pet flinched")
	}
}
