package app

const (
	followFor = 60 * 60 // ticks before it gives up on the pointer
	needy     = 40      // food or happiness below this, it asks for attention
	reach     = 60      // this close, it holds still so it can be clicked
)

// beside is the next window position on the way to sit just below and right of
// the pointer, so it covers nothing being clicked. Once the pointer is within
// reach it stays put: a pet that moved away could never be caught. The w x h
// window stays within mw x mh.
func beside(wx, wy, mx, my, w, h, mw, mh int) (x, y int, there bool) {
	if mx >= wx-reach && mx < wx+w+reach && my >= wy-reach && my < wy+h+reach {
		return wx, wy, true
	}
	tx, ty := mx+24, my-h/3
	if tx > mw-w { // no room on the right
		tx = mx - w - 24
	}
	tx, ty = max(0, min(mw-w, tx)), max(0, min(mh-h, ty))
	step := func(from, to int) int { return from + max(-3, min(3, to-from)) }
	x, y = step(wx, tx), step(wy, ty)
	return x, y, x == tx && y == ty
}

// startFollow sends it trotting after the pointer: just until it gets there,
// or, asked for from the menu, staying with it until clicked.
func (g *game) startFollow(stay bool) { g.chase, g.stay, g.scene = g.frame+followFor, stay, "" }
