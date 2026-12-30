package app

import (
	"time"

	"nibble/internal/pet"
)

// A bored pet asks to play: a few steps towards the pointer, a wiggle and a
// silent bubble. It never starts a game by itself.
const (
	boredAfter = 10 * 60 * 60 // ticks without a click before it is bored
	askFor     = 30 * 60      // how long it waits for an answer
	askGap     = 20 * 60 * 60 // between one request and the next
	askRest    = 60 * 60 * 60 // after being ignored twice
	stepFor    = 90           // ticks it walks before it asks, 2 window px each
	invite     = "play?"
)

// boredIn is how long it waits to be noticed: restless pets half as long,
// patient ones twice. askGap still limits how often it asks.
func (g *game) boredIn() int {
	switch pet.Lean(g.p.Traits.Patience) {
	case 1:
		return 2 * boredAfter
	case -1:
		return boredAfter / 2
	}
	return boredAfter
}

// steps is how long it walks towards you to ask: a shy one stays put.
func (g *game) steps() int { return (1 + pet.Lean(g.p.Traits.Courage)) * stepFor }

func (g *game) asking() bool { return g.frame < g.askEnd }

// mayAsk is false whenever a request would be unwelcome, or has been turned off.
func (g *game) mayAsk(now time.Time) bool {
	p := g.p
	return p.Stage > 0 && !p.Dead && !p.Asleep && !p.Sick && !p.Plain && !p.NoMoods && !p.NoSurprises &&
		g.focus.phase != "focus" && !now.Before(g.focus.calm) &&
		g.panel == "" && g.fetch == nil && g.seek == nil && g.frame >= g.chase
}

func (g *game) updateAsk(now time.Time) {
	if g.askEnd == 0 {
		busy := g.dragging || g.frame < g.saidUntil || g.action != "" && g.action != "idle"
		isBored := g.frame-g.touched >= g.boredIn() || g.p.Happy < needy
		if g.frame >= g.askNext && !busy && isBored && g.mayAsk(now) {
			g.action, g.scene = "", ""
			g.askStart, g.askEnd, g.askNext = g.frame, g.frame+askFor, g.frame+askGap
			g.said, g.saidUntil = invite, g.askEnd
		}
		return
	}
	if g.dragging { // the release decides: a click accepts
		return
	}
	switch {
	case g.touched >= g.askStart || !g.mayAsk(now): // busy with something else
		g.dropAsk()
	case !g.asking():
		g.dropAsk()
		if g.ignored++; g.ignored >= 2 {
			g.ignored, g.askNext = 0, g.frame+askRest
		}
	}
}

func (g *game) dropAsk() {
	g.askEnd = 0
	if g.said == invite {
		g.saidUntil = 0
	}
}

// accept starts the game it was asking for.
func (g *game) accept() {
	g.dropAsk()
	g.ignored, g.action, g.scene = 0, "", ""
	g.act("hide & seek")
}

// stepToward is the next window x on the way to the pointer at mx, for a w wide
// window on an mw wide screen. It stops beside the pointer, not on it.
func stepToward(wx, mx, w, mw int) int {
	switch {
	case mx < wx-reach:
		return max(0, wx-2)
	case mx >= wx+w+reach:
		return min(mw-w, wx+2)
	}
	return wx
}
