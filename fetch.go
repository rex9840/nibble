package main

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

// fetch is a ball game in a screen-wide strip. Positions are x in the strip;
// ball height is measured up from the floor.
type fetch struct {
	pet, ball, height, vx, vy float64
	flying, out               bool // out: a ball is waiting to be caught
	caught, idle              int
}

// throw sends the ball from the pet towards x.
func (f *fetch) throw(x float64) {
	const air = 60 // ticks until the first bounce
	f.ball, f.height, f.vy = f.pet, 40, 4
	f.vx = (x - f.pet) / air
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
	x, _ := ebiten.WindowPosition()
	mw, mh := ebiten.Monitor().Size()
	g.fetch = &fetch{pet: float64(x + g.w/2)}
	g.w, g.h = mw, smallH
	ebiten.SetWindowSize(g.w, g.h)
	ebiten.SetWindowPosition(0, mh-g.h-floor)
}

func (g *game) endFetch() {
	_, y := ebiten.WindowPosition()
	mw, _ := ebiten.Monitor().Size()
	x := max(0, min(mw-smallW, int(g.fetch.pet)-smallW/2))
	g.fetch, g.w, g.h = nil, smallW, smallH
	ebiten.SetWindowSize(g.w, g.h)
	ebiten.SetWindowPosition(x, y)
}

func (g *game) updateFetch() {
	f := g.fetch
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !f.out {
		x, _ := ebiten.CursorPosition()
		f.throw(float64(max(petW/2, min(g.w-petW/2, x))))
		g.beep(660)
	}
	if f.step() {
		g.happyUntil = g.frame + 60
		g.beep(784, 1047)
	}
	if f.over() && g.frame >= g.happyUntil || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		g.endFetch()
	}
}

func (g *game) drawFetch(screen *ebiten.Image) {
	f := g.fetch
	img := ebiten.NewImageFromImage(g.picture())
	defer img.Deallocate()
	op := &ebiten.DrawImageOptions{}
	k := float64(petW) / float64(img.Bounds().Dx())
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(f.pet-petW/2, float64(g.h-petW))
	screen.DrawImage(img, op)
	if f.out {
		x, y := int(f.ball), g.h-ballRadius*2-int(f.height)
		card(screen, x-ballRadius, y, ballRadius*2, ballRadius*2, night, rosy)
	} else if !f.over() {
		say := "click to throw, right-click to stop"
		w := len(say)*7 + 14
		x := max(0, min(g.w-w, int(f.pet)-w/2))
		card(screen, x, 0, w, 19, night, paper)
		write(screen, say, x+7, 3, night)
	}
}
