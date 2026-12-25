package app

import (
	"testing"

	"nibble/internal/art"
	"nibble/internal/pet"
)

func TestPerformNeverRepeats(t *testing.T) {
	g := &game{p: pet.New(1, "")}
	g.p.Stage = 1
	for range 200 {
		before := g.scene
		g.perform("eat", "feed", 60)
		if g.scene == "" || g.scene == before {
			t.Fatalf("%q after %q", g.scene, before)
		}
	}
}

func TestEverySpecialDayHasAShow(t *testing.T) {
	for day, name := range pet.Specials {
		if len(art.Scenes(name, "adult")) == 0 {
			t.Errorf("day %d: no scene for %q", day, name)
		}
	}
}
