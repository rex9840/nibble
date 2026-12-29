package app

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"nibble/internal/art"
	"nibble/internal/pet"
)

// tunes gives each thing you do its own sound; 0 is a short rest.
var tunes = map[string][]float64{
	"feed":     {220, 0, 220, 0, 294},
	"play":     {659, 784, 988, 784, 988},
	"clean":    {880, 1175, 988, 1319, 1175, 1568},
	"medicine": {330, 294, 247, 0, 659},
	"sleep":    {523, 440, 349, 262},
	"wake":     {349, 440, 523, 698},
	"pat":      {880, 1047},
	"pout":     {233, 196},
	"dizzy":    {600, 450, 340, 250},
	"pop":      {1319, 1760},
	"win":      {523, 659, 784, 1047, 0, 1047},
	"lose":     {392, 330, 262},
}

func (g *game) tune(name string) { g.beep(tunes[name]...) }

// targets are where a special day's three things appear, in pet pixels.
var targets = []image.Point{{1, 3}, {23, 2}, {0, 14}}

// favours is what to click on each special day.
var favours = map[string]string{
	"birthday": "cake", "balloon day": "balloon", "splash day": "bubble", "picnic": "riceball", "rainbow day": "spark",
	"snow day": "snowball", "star night": "star", "friend visit": "heart", "gift day": "gift", "fireworks": "burst",
}

// offerFor is the least time a special day stays open. It matters with -fast,
// where the next one comes within seconds.
const offerFor = 5 * 60 * 60

// open is the special day on offer: the latest one, even if it began while the
// app was closed, until a newer one takes over.
func (g *game) open() (name, key string) {
	name, n := pet.LastSpecial(g.p.Age)
	if g.offer == "" || n != g.offerDay && g.frame-g.offerSince >= offerFor {
		g.offer, g.offerDay, g.offerSince = name, n, g.frame
	}
	return g.offer, fmt.Sprint(g.offerDay)
}

// special is the open celebration, if it has not been played yet.
func (g *game) special() (name, today string) {
	p := g.p
	name, today = g.open()
	if g.ghost || p.Stage == 0 || p.Dead || p.Asleep || p.Plain || g.focus.phase == "focus" || g.fetch != nil || g.seek != nil || g.panel != "" || p.Played == today {
		return "", today
	}
	return name, today
}

// pop takes a click at window position x, y and reports whether it hit one of
// the special day's things. All three finish the game.
func (g *game) pop(x, y int) bool {
	name, today := g.special()
	if name == "" {
		return false
	}
	if g.popDay != today {
		g.popDay, g.popped = today, [3]bool{}
	}
	at := image.Pt((x-(g.w-petW)/2)/scale, (y-(g.h-petW))/scale)
	for i, t := range targets {
		if g.popped[i] || !at.In(image.Rect(t.X-1, t.Y-1, t.X+8, t.Y+9)) {
			continue
		}
		g.popped[i] = true
		g.happyUntil = g.frame + 60
		if g.popped != [3]bool{true, true, true} {
			g.tune("pop")
			return true
		}
		g.p.Played = today
		g.p.Happy = min(100, g.p.Happy+20)
		g.collect(name)
		g.perform("idle", name, showFor)
		g.said, g.saidUntil = "yay!", g.frame+180 // the window fits 14 characters
		g.tune("win")
		g.save()
		return true
	}
	return false
}

func (g *game) drawTargets(screen *ebiten.Image) {
	name, today := g.special()
	if name == "" {
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, art.Size, art.Size))
	for i, t := range targets {
		if g.popDay != today || !g.popped[i] {
			art.Item(img, favours[name], t.X, t.Y, g.frame+i*9)
		}
	}
	layer := ebiten.NewImageFromImage(img)
	defer layer.Deallocate()
	art.Rim(img)
	layer.WritePixels(img.Pix)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(g.w-petW)/2, float64(g.h-petW))
	screen.DrawImage(layer, op)
}

// keepsakes are everything that can be collected: rare moments, then the
// special days, which count once their game is played.
func keepsakes() []string {
	list := append(art.Scenes("surprise", ""), art.Scenes("burst", "")...)
	for day := 1; day <= pet.MonthDays; day++ {
		if name := pet.Specials[day]; name != "" {
			list = append(list, name)
		}
	}
	return list
}

func (g *game) collect(name string) {
	if !slices.Contains(g.p.Seen, name) {
		g.p.Seen = append(g.p.Seen, name)
	}
}

// hint names a sticker, or says how to get one not seen yet.
func hint(name string, seen bool) string {
	switch {
	case seen:
		return name
	case len(art.Scenes(name, "")) > 0: // only special days name an activity
		return "special day"
	}
	return "rare surprise"
}

const cell, columns = 34, 5

// drawCollection is a sticker page: a picture for each one seen, else "?".
func (g *game) drawCollection(s *ebiten.Image) {
	card(s, 2, menuTop, openW-4, menuH-2, lilac, night)
	list := keepsakes()
	stage := g.p.StageName()
	if g.p.Stage == 0 {
		stage = "baby"
	}
	mx, my := ebiten.CursorPosition()
	title := fmt.Sprintf("collection %d/%d", len(g.p.Seen), len(list))
	for i, name := range list {
		x, y := 5+i%columns*cell, menuTop+22+i/columns*cell
		seen := slices.Contains(g.p.Seen, name)
		card(s, x, y, cell-2, cell-2, plum, plum)
		if (image.Point{mx, my}).In(image.Rect(x, y, x+cell-2, y+cell-2)) {
			title = hint(name, seen)
		}
		if !seen {
			write(s, "?", x+13, y+9, lilac)
			continue
		}
		scene := name
		if days := art.Scenes(name, stage); len(days) > 0 { // a special day
			scene = days[0]
		}
		colour, pattern := g.p.Looks()
		img := ebiten.NewImageFromImage(art.Draw(art.Look{Stage: stage, Color: colour, Pattern: pattern, Scene: scene, Frame: 20}))
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(x), float64(y))
		s.DrawImage(img, op)
		img.Deallocate()
	}
	write(s, title, (openW-7*len(title))/2, menuTop+5, sunny)
}
