package app

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	catches    = 3
	fetchIdle  = 20 * 60 // ticks without a throw before the game ends
	ballRadius = 6
	run        = 6 // pet speed while chasing, px per tick
)

// fetch is a ball game in a screen-wide strip whose ends join up, as in Snake.
// x positions keep counting past the ends, so the pet follows the ball the same
// way round; around() gives the place on screen. Height is up from the floor.
type fetch struct {
	pet, ball, height, vx, vy float64
	flying, out               bool // out: a ball is waiting to be caught
	caught, idle              int
	charge                    int // ticks the button has been held
}

// around puts x back on a screen w wide.
func around(x, w float64) float64 { return x - w*math.Floor(x/w) }

// power is 0 for a tap and 1 after holding for about a second.
func power(ticks int) float64 { return max(0, min(1, float64(ticks-12)/60)) }

// throw sends the ball from the pet towards x. A hard throw goes extra px
// further the same way.
func (f *fetch) throw(x, extra float64) {
	const air = 60 // ticks until the first bounce
	f.ball, f.height, f.vy = f.pet, 40, 4
	f.vx = (x - f.pet + math.Copysign(extra, x-f.pet)) / air
	f.flying, f.out, f.idle = true, true, 0
}

// step moves the ball and the pet, and reports a catch.
func (f *fetch) step() bool {
	f.idle++
	if !f.out {
		return false
	}
	if f.flying {
		f.ball += f.vx
		f.height += f.vy
		f.vy -= 0.18
		if f.height <= 0 {
			f.height, f.vy, f.vx = 0, -f.vy*0.6, f.vx*0.6
			f.flying = f.vy > 0.8
		}
	}
	if d := f.ball - f.pet; math.Abs(d) > run {
		f.pet += math.Copysign(run, d)
	} else if !f.flying || f.height < 20 {
		f.out = false
		f.caught++
		return true
	}
	return false
}

func (f *fetch) over() bool { return f.caught >= catches || f.idle > fetchIdle }

func (g *game) startFetch() {
	g.fetch = &fetch{pet: g.openStrip()}
}

// openStrip widens the window to the whole screen for a game, and returns
// where the pet was in it, in picture units.
func (g *game) openStrip() float64 {
	x, _ := ebiten.WindowPosition()
	mw, mh := ebiten.Monitor().Size()
	k := float64(g.zoom(300)) / 300
	at := float64(x+g.zoom(g.w)/2) / k
	g.w, g.h = int(float64(mw)/k), smallH
	ebiten.SetWindowSize(mw, g.zoom(g.h))
	ebiten.SetWindowPosition(0, mh-g.zoom(g.h)-floor)
	return at
}

// closeStrip shrinks the window back around a pet at x in the strip.
func (g *game) closeStrip(x float64) {
	_, y := ebiten.WindowPosition()
	mw, _ := ebiten.Monitor().Size()
	left := max(0, min(mw-g.zoom(smallW), g.zoom(int(x)-smallW/2)))
	g.w, g.h = smallW, smallH
	ebiten.SetWindowSize(g.zoom(g.w), g.zoom(g.h))
	ebiten.SetWindowPosition(left, y)
}

func (g *game) endFetch() {
	switch {
	case g.fetch.caught >= catches:
		g.perform("play", "win", 300)
		g.p.Feel("won")
		g.tune("win")
	case !g.p.NoMoods:
		g.perform("lose", "lose", 240)
		g.tune("lose")
	}
	at := around(g.fetch.pet, float64(g.w))
	g.fetch = nil
	g.closeStrip(at)
}

func (g *game) updateFetch() {
	f := g.fetch
	switch {
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !f.out:
		f.pet = around(f.pet, float64(g.w))
		f.charge = 1
	case f.charge > 0 && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft):
		f.charge++
		f.idle = 0
	case f.charge > 0: // let go: throw
		x, _ := ebiten.CursorPosition()
		f.throw(float64(max(petW/2, min(g.w-petW/2, x))), power(f.charge)*float64(g.w))
		f.charge = 0
		g.beep(660)
	}
	if f.step() {
		g.happyUntil = g.frame + 60
		g.beep(784, 1047)
	}
	if f.over() && g.frame >= g.happyUntil || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.endFetch()
	}
}

func (g *game) drawFetch(screen *ebiten.Image) {
	f := g.fetch
	img := ebiten.NewImageFromImage(g.picture())
	defer img.Deallocate()
	k := float64(petW) / float64(img.Bounds().Dx())
	sw := float64(g.w)
	pet, ball := around(f.pet, sw), around(f.ball, sw)
	for _, shift := range []float64{-sw, 0, sw} { // half on each end while crossing
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(k, k)
		op.GeoM.Translate(pet+shift-petW/2, float64(g.h-petW))
		screen.DrawImage(img, op)
		if f.out {
			x, y := int(ball+shift), g.h-ballRadius*2-int(f.height)
			card(screen, x-ballRadius, y, ballRadius*2, ballRadius*2, night, rosy)
		}
	}
	if f.charge > 0 { // power bar
		x := int(pet) - 30
		card(screen, x, 4, 60, 10, night, paper)
		box(screen, x+2, 6, int(56*power(f.charge)), 6, rosy)
	} else if !f.out && !f.over() {
		say := "click: throw, hold: throw hard, right-click: stop"
		w := len(say)*7 + 14
		x := max(0, min(g.w-w, int(pet)-w/2))
		card(screen, x, 0, w, 19, night, paper)
		write(screen, say, x+7, 3, night)
	}
}
