// Package art draws Nibble as 32x32 pixel images.
package art

import (
	"image"
	"image/color"
	"math"
)

const Size = 32

type Look struct {
	Stage, Form, Mood string // mood: happy, sad, sick, sleep, dead
	Frame             int
	Dirty             bool
	Action            string // "", walk, eat, play
}

var (
	ink    = color.RGBA{28, 22, 48, 255}
	white  = color.RGBA{255, 255, 255, 255}
	pink   = color.RGBA{255, 130, 160, 255}
	brown  = color.RGBA{140, 95, 55, 255}
	leaf   = color.RGBA{90, 190, 90, 255}
	gold   = color.RGBA{255, 214, 80, 255}
	cream  = color.RGBA{248, 236, 208, 255}
	bodies = map[string]color.RGBA{
		"baby": {150, 170, 255, 255}, "child": {128, 145, 245, 255}, "teen": {118, 110, 225, 255},
		"lumen": {120, 205, 245, 255}, "moss": {120, 185, 140, 255}, "grump": {185, 95, 120, 255},
	}
	radius = map[string][2]float64{"baby": {7, 6}, "child": {9, 8}, "teen": {9, 10}, "adult": {11, 10}, "elder": {11, 9}}
)

func Draw(l Look) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, Size, Size))
	set := func(x, y int, c color.RGBA) { img.SetRGBA(x, y, c) }
	beat := l.Frame / 20 % 2 // slow two-frame idle

	// blob: filled ellipse sitting on row 29, with a 1px outline
	blob := func(rx, ry float64, fill color.RGBA) (top int) {
		cy := 29 - ry
		inside := func(x, y int) bool {
			dx, dy := (float64(x)-15.5)/rx, (float64(y)-cy)/ry
			return dx*dx+dy*dy <= 1
		}
		for y := 0; y < Size; y++ {
			for x := 0; x < Size; x++ {
				if !inside(x, y) {
					continue
				}
				if inside(x-1, y) && inside(x+1, y) && inside(x, y-1) && inside(x, y+1) {
					set(x, y, fill)
				} else {
					set(x, y, ink)
				}
			}
		}
		return int(math.Ceil(cy - ry))
	}

	if l.Stage == "egg" {
		blob(8, 11, cream)
		for _, s := range [][2]int{{12, 13}, {19, 16}, {14, 22}, {20, 24}, {17, 10}} {
			for _, d := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				set(s[0]+d[0]+beat, s[1]+d[1], bodies["child"])
			}
		}
		return img
	}

	if l.Mood == "dead" { // little memorial stone
		grey := color.RGBA{165, 165, 180, 255}
		top := blob(9, 11, grey)
		for y := 24; y < 29; y++ {
			for x := 7; x < 25; x++ {
				set(x, y, grey)
			}
			set(6, y, ink)
			set(25, y, ink)
		}
		for x := 6; x <= 25; x++ {
			set(x, 29, ink)
		}
		for d := 0; d < 7; d++ {
			set(15, top+5+d, ink)
			set(16, top+5+d, ink)
		}
		for x := 13; x <= 18; x++ {
			set(x, top+7, ink)
		}
		return img
	}

	r := radius[l.Stage]
	if l.Action == "walk" || l.Action == "play" {
		beat = l.Frame / 8 % 2
	}
	rx, ry := r[0]+float64(beat)*0.6, r[1]-float64(beat)*0.6
	fill, ok := bodies[l.Form]
	if !ok {
		fill = bodies[l.Stage]
	}
	if l.Stage == "elder" && l.Form == "" {
		fill = bodies["teen"]
	}
	if l.Mood == "sick" {
		fill = color.RGBA{170, 205, 150, 255}
	}
	top := blob(rx, ry, fill)
	cy := int(29 - ry)
	lift := [2]int{}
	if l.Action == "walk" {
		lift[beat] = 1
	}
	for i, x := range []int{15 - int(rx)/2 - 1, 15 + int(rx)/2} {
		for dx := 0; dx < 3; dx++ {
			set(x+dx, 29-lift[i], ink)
		}
	}

	// head decoration per form
	switch {
	case l.Form == "lumen":
		set(15, top-1, ink)
		set(15, top-2, ink)
		for _, d := range [][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			set(15+d[0], top-4+d[1], gold)
		}
	case l.Form == "moss":
		set(16, top-1, ink)
		for _, d := range [][2]int{{0, -2}, {1, -2}, {1, -3}, {2, -3}, {-1, -2}, {-2, -3}} {
			set(16+d[0], top+d[1], leaf)
		}
	case l.Form == "grump":
		for _, x := range []int{10, 15, 20} {
			set(x, top, ink)
			set(x, top-1, ink)
			set(x+1, top, ink)
		}
	case l.Stage == "baby", l.Stage == "child", l.Stage == "teen": // ink curl
		set(16, top-1, ink)
		set(17, top-2, ink)
		set(18, top-2, ink)
	}
	highlight := white
	set(15-int(rx)/2, cy-int(ry)/2, highlight)
	set(16-int(rx)/2, cy-int(ry)/2, highlight)
	set(15-int(rx)/2, cy-int(ry)/2+1, highlight)

	// face
	lx, rxe, ey := 12, 18, cy-1
	blink := l.Frame%150 < 8
	for _, x := range []int{lx, rxe} {
		switch {
		case l.Mood == "sleep" || blink:
			set(x, ey+1, ink)
			set(x+1, ey+1, ink)
		case l.Mood == "sick":
			set(x, ey, ink)
			set(x+1, ey+1, ink)
		default:
			for _, d := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				set(x+d[0], ey+d[1], ink)
			}
			set(x, ey, white)
		}
	}
	my := ey + 4
	switch l.Mood {
	case "happy":
		set(14, my, ink)
		set(15, my+1, ink)
		set(16, my+1, ink)
		set(17, my, ink)
		set(lx-1, my-1, pink)
		set(rxe+2, my-1, pink)
	case "sad", "sick":
		set(14, my+1, ink)
		set(15, my, ink)
		set(16, my, ink)
		set(17, my+1, ink)
	default:
		set(15, my, ink)
		set(16, my, ink)
	}
	switch l.Action {
	case "eat": // chomping mouth and a shrinking cookie
		if l.Frame/8%2 == 0 {
			for _, d := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				set(15+d[0], my+d[1], ink)
			}
		}
		for x := 0; x < 4-l.Frame/30%4; x++ {
			set(27+x, 27, brown)
			set(27+x, 28, brown)
		}
	case "play": // bouncing ball
		by := 26 - int(math.Abs(math.Sin(float64(l.Frame)/9))*20)
		for _, d := range [][2]int{{1, 0}, {2, 0}, {0, 1}, {1, 1}, {2, 1}, {3, 1}, {0, 2}, {1, 2}, {2, 2}, {3, 2}, {1, 3}, {2, 3}} {
			set(27+d[0], by+d[1], pink)
		}
	}
	if l.Stage == "elder" { // moustache
		for x := 12; x <= 19; x++ {
			set(x, my-1, white)
		}
	}
	if l.Mood == "sleep" { // floating z
		for _, d := range [][2]int{{0, 0}, {1, 0}, {2, 0}, {1, 1}, {0, 2}, {1, 2}, {2, 2}} {
			set(26+d[0], 6-beat+d[1], white)
		}
	}
	if l.Dirty {
		for _, d := range [][2]int{{2, 0}, {1, 1}, {2, 1}, {3, 1}, {0, 2}, {1, 2}, {2, 2}, {3, 2}, {4, 2}} {
			set(1+d[0], 27+d[1], brown)
		}
	}
	return img
}
