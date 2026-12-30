package app

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// awayAfter is how long the pointer may stay still before nobody is counted as
// being there to look after the pet.
const awayAfter = 10 * time.Minute

// presence watches the pointer, anywhere on the screen, to tell an empty desk
// from a pet being ignored.
type presence struct {
	wx, wy, mx, my int
	steady         int // ticks the pet's window has stayed put
	seen           time.Time
}

// see takes the pet's window at wx, wy and the pointer at mx, my. Readings from
// a moving window are skipped, as the pet's own walk shifts them.
func (u *presence) see(wx, wy, mx, my int, now time.Time) {
	if wx != u.wx || wy != u.wy {
		u.steady = 0
	} else {
		u.steady++
	}
	moved := max(mx-u.mx, u.mx-mx, my-u.my, u.my-my) > 2
	if u.seen.IsZero() || moved && u.steady > 1 {
		u.seen = now
	}
	u.wx, u.wy, u.mx, u.my = wx, wy, mx, my
}

func (u *presence) here(now time.Time) bool { return now.Sub(u.seen) < awayAfter }

// lookAround reads this tick's window and pointer.
func (g *game) lookAround(now time.Time) {
	wx, wy := ebiten.WindowPosition()
	mx, my := ebiten.CursorPosition()
	g.user.see(wx, wy, wx+g.zoom(mx), wy+g.zoom(my), now)
}
