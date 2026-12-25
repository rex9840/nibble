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

func TestSpecialDayGame(t *testing.T) {
	g := &game{p: pet.New(1, ""), w: smallW, h: smallH}
	g.p.Mute, g.p.Stage, g.p.Age = true, 1, 3*pet.DayLength // balloon day
	g.path = t.TempDir() + "/save.json"
	for _, at := range targets {
		if !g.pop((g.w-petW)/2+(at.X+2)*scale, g.h-petW+(at.Y+2)*scale) {
			t.Fatal("missed", at)
		}
	}
	if len(g.p.Seen) != 1 || g.p.Seen[0] != "balloon day" || g.p.Played == "" {
		t.Fatal(g.p.Seen, g.p.Played)
	}
	if name, _ := g.special(); name != "" {
		t.Fatal("can be played twice")
	}
	for day, name := range pet.Specials {
		if favours[name] == "" {
			t.Error("nothing to click on day", day)
		}
	}
	if rows := (len(keepsakes()) + columns - 1) / columns; 22+rows*cell > menuH {
		t.Error("collection does not fit:", rows, "rows")
	}
}
