package app

import (
	"math/rand/v2"
	"time"

	"nibble/internal/art"
)

const (
	alone     = 2 * 60 * 60 // ticks without a click before it plays by itself
	showEvery = 10 * 60     // then one performance this often
	showFor   = 7 * 60
	oddsOf    = 30 // a surprise about every 5 minutes
)

// perform starts one of the activity's scenes, never the same one twice running.
// action is what strolling and custom skins see.
func (g *game) perform(action, activity string, ticks int) {
	list := art.Scenes(activity, g.p.StageName())
	i := rand.IntN(len(list))
	if list[i] == g.recent {
		i = (i + 1) % len(list)
	}
	g.action, g.scene, g.recent = action, list[i], list[i]
	g.sceneStart, g.actionEnd = g.frame, g.frame+ticks
	if g.skin == nil && (activity == "surprise" || activity == "burst") { // skins show no scenes
		g.collect(g.scene)
	}
}

// ambient is the scene for a lasting state; it changes every 20 seconds.
func (g *game) ambient(activity string) string {
	list := art.Scenes(activity, g.p.StageName())
	return list[g.frame/1200%len(list)]
}

// quiet reports whether it is a fine moment to perform unasked.
func (g *game) quiet() bool {
	p := g.p
	if g.action != "" || g.dragging || g.fetch != nil || g.seek != nil || g.frame < g.chase || g.panel != "" || g.focus.phase == "focus" || p.Plain || p.Dead || p.Asleep {
		return false
	}
	m := g.mood()
	return m != "sad" && m != "sick"
}

// playAlone lets a pet nobody has touched for a while amuse itself. Special
// days are celebrated, and surprises happen, touched or not.
func (g *game) playAlone() {
	p := g.p
	if p.Stage > 0 && g.celebrate() {
		return
	}
	if g.frame%showEvery != 0 || !g.quiet() {
		return
	}
	switch {
	// now and then, left alone, it runs off to hide and be noticed
	case p.Stage > 0 && !p.NoSurprises && g.frame-g.touched >= alone && rand.IntN(oddsOf*2) == 0:
		g.startSeek()
	// bored or in need, it comes over to the pointer
	case p.Stage > 0 && !p.NoSurprises && (g.frame-g.touched >= alone || p.Food < needy || p.Happy < needy) && rand.IntN(oddsOf) == 0:
		g.startFollow(false)
	case p.Stage > 0 && !p.NoSurprises && rand.IntN(oddsOf) == 0:
		g.perform("idle", "surprise", showFor)
	case g.frame-g.touched >= alone:
		g.perform("idle", "idle", showFor)
	}
}

// celebrate greets the open special day once, as soon as there is a quiet moment.
func (g *game) celebrate() bool {
	name, today := g.open()
	if g.p.Greeted == today || !g.quiet() {
		return false
	}
	g.p.Greeted = today
	g.perform("idle", name, showFor)
	g.said, g.saidUntil = name+"!", g.frame+showFor
	return true
}

// pat answers a click on the pet. Too many in a row and it has had enough.
func (g *game) pat() {
	g.p.Neglect = 0
	if g.frame-g.pattedAt > 2*60 {
		g.pats = 0
	}
	g.pats, g.pattedAt = g.pats+1, g.frame
	g.happyUntil = g.frame + 60
	switch {
	case g.p.Asleep:
	case g.pats > 6 && !g.p.NoMoods:
		g.happyUntil = 0
		g.perform("pout", "pout", 180)
		g.tune("pout")
		return
	case !g.p.NoSurprises && rand.IntN(25) == 0:
		g.perform("pat", "burst", 180)
	default:
		g.perform("pat", "pat", 90)
	}
	g.tune("pat")
}

// hat is the one earned, except on Christmas Day.
func (g *game) hat(now time.Time) string {
	if now.Month() == time.December && now.Day() == 25 && !g.p.NoHat {
		return "santa"
	}
	return g.p.Hat()
}
