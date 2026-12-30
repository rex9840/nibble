package app

import (
	"image/color"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	finds    = 3
	scamper  = 5       // window px per tick while running to a spot
	giveUp   = 60 * 60 // ticks hidden before it comes out by itself
	cheer    = 120     // ticks it celebrates being found
	peekUp   = -38     // how high it pops above its bush to look out
	ducked   = 14      // and how low it ducks to hide
	apart    = 250     // the next hiding place is at least this far away
	calltime = 4 * 60  // ticks between one call for attention and the next
)

const (
	running = iota // on the way to a hiding place
	hidden
	found
	homing // on the way back to where the game began
)

// calls are what it says from under the bush to be noticed.
var calls = []string{"psst!", "find me!", "over here!", "hehe!"}

// seek is hide and seek: the pet runs somewhere on the screen, hides under a
// bush, and calls until it is clicked. Positions are of the window.
type seek struct {
	phase, ticks, found int
	x, y                int // where it is heading
	homeX, homeY        int
}

// move takes one step from x, y towards the target and reports arrival.
func (s *seek) move(x, y int) (int, int, bool) {
	step := func(from, to int) int { return from + max(-scamper, min(scamper, to-from)) }
	x, y = step(x, s.x), step(y, s.y)
	return x, y, x == s.x && y == s.y
}

// spot picks a hiding place in a w x h area, well away from x, y if it can.
func spot(x, y, w, h int) (int, int) {
	var nx, ny int
	for range 20 {
		nx, ny = rand.IntN(max(1, w)), rand.IntN(max(1, h))
		if dx, dy := nx-x, ny-y; dx*dx+dy*dy >= apart*apart {
			break
		}
	}
	return nx, ny
}

func (s *seek) to(phase int) { s.phase, s.ticks = phase, 0 }

// find is a click on the hiding pet.
func (s *seek) find() {
	if s.phase == hidden {
		s.found++
		s.to(found)
	}
}

// hideAgain sends it running to a new place.
func (g *game) hideAgain() {
	x, y := ebiten.WindowPosition()
	mw, mh := ebiten.Monitor().Size()
	g.seek.x, g.seek.y = spot(x, y, mw-g.zoom(smallW), mh-g.zoom(smallH)-floor)
	g.seek.to(running)
}

func (g *game) startSeek() {
	x, y := ebiten.WindowPosition()
	g.seek = &seek{homeX: x, homeY: y}
	g.panel = ""
	g.resize() // back to the pet's own window before running off
	g.seek.homeX, g.seek.homeY = ebiten.WindowPosition()
	g.hideAgain()
}

func (g *game) goHome() {
	s := g.seek
	s.x, s.y = s.homeX, s.homeY
	g.scene = ""
	s.to(homing)
}

func (g *game) updateSeek() {
	s := g.seek
	s.ticks++
	left := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if left {
		g.touched = g.frame
	}
	if s.phase != homing && (inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) || inpututil.IsKeyJustPressed(ebiten.KeyEscape)) {
		g.goHome()
	}
	switch s.phase {
	case running, homing:
		g.action, g.actionEnd = "walk", g.frame+1
		x, y := ebiten.WindowPosition()
		x, y, there := s.move(x, y)
		ebiten.SetWindowPosition(x, y)
		if !there {
			return
		}
		g.action = ""
		if s.phase == running {
			s.to(hidden)
			g.tune("pop")
			return
		}
		g.seek = nil
		if s.found >= finds {
			g.perform("play", "win", 300)
			g.p.Feel("won")
			g.tune("win")
		}
	case hidden:
		switch {
		case left && s.ticks > 24:
			s.find()
			g.happyUntil = g.frame + cheer
			g.perform("pat", "pat", cheer)
			g.tune("pop")
		case s.ticks > giveUp:
			g.goHome()
		case s.ticks%calltime == 0:
			g.beep(988, 1319) // yoo-hoo
		}
	case found:
		switch {
		case s.ticks < cheer:
		case s.found >= finds:
			g.goHome()
		default:
			g.hideAgain()
		}
	}
}

func (g *game) drawSeek(screen *ebiten.Image) {
	s := g.seek
	img := ebiten.NewImageFromImage(g.picture())
	defer img.Deallocate()
	op := &ebiten.DrawImageOptions{}
	k := float64(petW) / float64(img.Bounds().Dx())
	op.GeoM.Scale(k, k)
	down, say := 0, ""
	switch s.phase {
	case hidden:
		down = ducked
		if s.ticks%180 < 70 {
			down = peekUp
		}
		if s.ticks%calltime < 120 {
			say = calls[s.ticks/calltime%len(calls)]
		}
	case found:
		say = "you found me!"
	}
	op.GeoM.Translate(float64(g.w-petW)/2, float64(g.h-petW+down))
	screen.DrawImage(img, op)
	if s.phase == hidden {
		shake := 0
		if s.ticks%90 < 16 { // the bush gives it away
			shake = s.ticks/4%2*4 - 2
		}
		drawBush(screen, float32(g.w/2+shake), float32(g.h))
	}
	if say == "" {
		return
	}
	w := len(say)*7 + 14
	x := (g.w - w) / 2
	card(screen, x, 0, w, 19, night, paper)
	write(screen, say, x+7, 3, night)
}

// drawBush draws a round leafy bush standing on floor y, centred on x.
func drawBush(s *ebiten.Image, x, y float32) {
	dark := color.RGBA{28, 70, 48, 255}
	leaf := color.RGBA{72, 160, 84, 255}
	light := color.RGBA{112, 196, 104, 255}
	lumps := [][3]float32{{-24, -20, 22}, {24, -20, 22}, {-22, -40, 22}, {22, -40, 22}, {0, -42, 28}, {0, -18, 24}}
	for _, l := range lumps {
		vector.DrawFilledCircle(s, x+l[0], y+l[1], l[2]+2, dark, false)
	}
	for _, l := range lumps {
		vector.DrawFilledCircle(s, x+l[0], y+l[1], l[2], leaf, false)
	}
	for _, l := range [][2]float32{{-30, -26}, {-6, -52}, {20, -30}, {6, -18}} {
		vector.DrawFilledCircle(s, x+l[0], y+l[1], 5, light, false)
	}
}
