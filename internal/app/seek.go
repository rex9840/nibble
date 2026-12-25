package app

import (
	"image/color"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	bushes   = 5
	bushHalf = 46 // half a bush's width
	bushTall = 68
	finds    = 3
	seekIdle = 30 * 60 // ticks without a click before the game ends
	cheer    = 100     // ticks the pet shows itself after being found
	peekUp   = -38     // how high it pops above its bush to look out
	sunk     = 14      // and how low it ducks to hide
)

// seek is hide and seek: the pet hides behind one of the bushes in a
// screen-wide strip, peeks out now and then, and is clicked to be found.
// Positions are in picture units.
type seek struct {
	spot          int // the bush it is behind
	found, misses int
	ticks, idle   int
	shown         int // ticks left of showing itself
	rustle, shook int // ticks left of a wrong bush shaking, and which
}

// bushX is the middle of bush i in a strip w wide.
func bushX(i, w int) int { return (2*i + 1) * w / (2 * bushes) }

// bushAt is the bush under x, y, or -1.
func bushAt(x, y, w, h int) int {
	for i := range bushes {
		if d := x - bushX(i, w); d >= -bushHalf && d <= bushHalf && y >= h-petW {
			return i
		}
	}
	return -1
}

// look clicks bush i and reports whether the pet was behind it.
func (s *seek) look(i int) bool {
	s.idle = 0
	if i != s.spot {
		s.misses++
		s.rustle, s.shook = 30, i
		return false
	}
	s.found++
	s.misses, s.shown = 0, cheer
	return true
}

// step runs one tick; once the pet has shown itself it hides somewhere new.
func (s *seek) step() {
	s.ticks++
	s.idle++
	s.rustle = max(0, s.rustle-1)
	if s.shown > 0 {
		if s.shown--; s.shown == 0 && s.found < finds {
			s.spot = (s.spot + 1 + rand.IntN(bushes-1)) % bushes
			s.ticks = 0
		}
	}
}

func (s *seek) won() bool  { return s.found >= finds && s.shown == 0 }
func (s *seek) over() bool { return s.won() || s.idle > seekIdle }

// peek is how far the pet is moved down behind its bush: peekUp is looking out.
// After two misses it stays up, so nobody is left stuck.
func (s *seek) peek() int {
	if s.misses >= 2 || s.ticks%180 < 70 {
		return peekUp
	}
	return sunk
}

func (g *game) startSeek() {
	g.openStrip()
	g.seek = &seek{spot: rand.IntN(bushes)}
}

func (g *game) endSeek() {
	s := g.seek
	at := bushX(s.spot, g.w)
	g.seek = nil
	g.closeStrip(float64(at))
	if s.won() {
		g.perform("play", "win", 300)
		g.tune("win")
	}
}

func (g *game) updateSeek() {
	s := g.seek
	s.step()
	switch {
	case s.over() || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) || inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.endSeek()
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && s.shown == 0 && s.ticks > 24: // not the menu's double click
		x, y := ebiten.CursorPosition()
		if i := bushAt(x, y, g.w, g.h); i >= 0 {
			if s.look(i) {
				g.happyUntil = g.frame + cheer
				g.perform("pat", "pat", cheer)
				g.tune("pop")
			} else {
				g.beep(220)
			}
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
	down := s.peek()
	if s.shown > 0 {
		down = 0
	}
	op.GeoM.Translate(float64(bushX(s.spot, g.w)-petW/2), float64(g.h-petW+down))
	front := s.shown > 0 // found: it hops out in front
	if !front {
		screen.DrawImage(img, op)
	}
	for i := range bushes {
		x := bushX(i, g.w)
		if i == s.shook && s.rustle > 0 {
			x += s.rustle/3%2*6 - 3
		}
		drawBush(screen, float32(x), float32(g.h))
	}
	if front {
		screen.DrawImage(img, op)
	}

	say := "where am i? (right-click: stop)"
	switch {
	case s.shown > 0:
		say = "you found me!"
	case s.rustle > 0:
		say = "not here!"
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
