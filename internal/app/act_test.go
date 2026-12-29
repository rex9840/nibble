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

func TestSpecialDayStaysOpen(t *testing.T) {
	g := &game{p: pet.New(1, "")}
	g.p.Stage, g.p.Age = 1, 5*pet.DayLength // the day after balloon day
	if name, _ := g.special(); name != "balloon day" {
		t.Fatal("missed day not offered:", name)
	}
	g.p.Age = 6 * pet.DayLength // splash day arrives at once, as with -fast
	if name, _ := g.special(); name != "balloon day" {
		t.Fatal("closed too soon:", name)
	}
	g.frame = offerFor
	if name, _ := g.special(); name != "splash day" {
		t.Fatal("never moved on:", name)
	}
}

func TestMessagesFitTheWindow(t *testing.T) {
	for _, name := range pet.Specials {
		if len(name+"!")*7+14 > smallW {
			t.Error("too wide:", name)
		}
	}
}

func TestPages(t *testing.T) {
	if escape("diary") != "menu" || escape("menu") != "" {
		t.Error("escape")
	}
	g := &game{p: pet.New(1, "")}
	g.turn(1)
	if g.scroll != 0 {
		t.Error("scrolled above the newest")
	}
	g.older = true
	g.turn(-1)
	g.older = false
	g.turn(-1)
	if g.scroll != 1 {
		t.Error("scrolled past the oldest:", g.scroll)
	}
	if got := hint("gift", false); got != "rare surprise" {
		t.Error(got)
	}
	if got := hint("snow day", false); got != "special day" {
		t.Error(got)
	}
}

// Left alone, hungry or not, it never chases the pointer or starts a game.
func TestNeverNagsUnasked(t *testing.T) {
	g := &game{p: pet.New(1, "")}
	g.p.Mute, g.p.Stage, g.p.Food, g.p.Happy = true, 1, 35, 80
	for i := 1; i <= 5000; i++ {
		g.frame, g.action = i*showEvery, ""
		g.playAlone()
		if g.chase != 0 || g.seek != nil {
			t.Fatal("came asking at frame", g.frame)
		}
	}
}
