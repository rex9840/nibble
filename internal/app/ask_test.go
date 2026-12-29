package app

import (
	"testing"
	"time"

	"nibble/internal/pet"
)

func bored() *game {
	g := &game{p: pet.New(1, ""), w: smallW, h: smallH, frame: boredAfter}
	g.p.Mute, g.p.Stage = true, 1
	return g
}

// ignore lets the current request run out.
func ignore(g *game) {
	g.frame = g.askEnd
	g.updateAsk(time.Now())
}

func TestAsksWhenBoredThenBacksOff(t *testing.T) {
	g := bored()
	g.updateAsk(time.Now())
	if !g.asking() || g.said != invite {
		t.Fatal("a bored pet did not ask")
	}
	start := g.frame
	ignore(g)
	g.frame = start + askGap - 1
	if g.updateAsk(time.Now()); g.asking() {
		t.Fatal("asked again too soon")
	}
	g.frame = start + askGap
	if g.updateAsk(time.Now()); !g.asking() {
		t.Fatal("never asked again")
	}
	ignore(g)
	ignored := g.frame
	g.frame = ignored + askRest - 1
	if g.updateAsk(time.Now()); g.asking() {
		t.Fatal("no rest after being ignored twice")
	}
	g.frame = ignored + askRest
	if g.updateAsk(time.Now()); !g.asking() {
		t.Fatal("never asked after resting")
	}
}

func TestDoesNotAsk(t *testing.T) {
	for name, set := range map[string]func(*game){
		"content":     func(g *game) { g.touched = g.frame - 1 },
		"focus":       func(g *game) { g.focus.phase = "focus" },
		"quiet spell": func(g *game) { g.focus.calm = time.Now().Add(time.Minute) },
		"moods off":   func(g *game) { g.p.NoMoods = true },
		"magic off":   func(g *game) { g.p.NoSurprises = true },
		"asleep":      func(g *game) { g.p.Asleep = true },
		"egg":         func(g *game) { g.p.Stage = 0 },
		"menu open":   func(g *game) { g.panel = "menu" },
	} {
		g := bored()
		set(g)
		if g.updateAsk(time.Now()); g.asking() {
			t.Error("asked:", name)
		}
	}
}

func TestOtherClickDropsTheRequest(t *testing.T) {
	g := bored()
	g.updateAsk(time.Now())
	g.frame++
	g.touched = g.frame
	g.updateAsk(time.Now())
	if g.asking() || g.saidUntil != 0 || g.ignored != 0 {
		t.Fatal("still asking, or counted as ignored")
	}
}

func TestStepsStopBesideThePointer(t *testing.T) {
	x := 0
	for range stepFor {
		x = stepToward(x, 2000, 100, 1920)
	}
	if x != 2*stepFor {
		t.Fatal("a few steps, not the whole way:", x)
	}
	if got := stepToward(500, 550, 100, 1920); got != 500 {
		t.Fatal("walked over the pointer:", got)
	}
	if got := stepToward(0, -50, 100, 1920); got != 0 {
		t.Fatal("left the screen:", got)
	}
}
