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
	Action            string // "", walk, eat, play, yawn, held, land
	Gaze              int    // eyes: -1 left, 1 right
	Hat               string // "", bow, cap, crown, santa
	Scene             string // a performance from Scenes; Frame then counts from its start
}

var (
	ink       = color.RGBA{28, 22, 48, 255}
	white     = color.RGBA{255, 255, 255, 255}
	pink      = color.RGBA{255, 130, 160, 255}
	blush     = color.RGBA{255, 160, 165, 255}
	brown     = color.RGBA{140, 95, 55, 255}
	leaf      = color.RGBA{90, 190, 90, 255}
	gold      = color.RGBA{255, 214, 80, 255}
	cream     = color.RGBA{248, 236, 208, 255}
	shellTint = color.RGBA{218, 200, 250, 255}
	dot       = map[string]color.RGBA{
		"": {176, 144, 236, 255}, "lumen": {245, 150, 40, 255}, "moss": {60, 165, 110, 255}, "grump": {140, 85, 180, 255},
	}
	bodies = map[string]color.RGBA{
		// body: cream, tinted by the adult form
		"baby": {253, 240, 212, 255}, "child": {253, 240, 212, 255}, "teen": {253, 240, 212, 255},
		"lumen": {255, 228, 140, 255}, "moss": {205, 238, 190, 255}, "grump": {214, 190, 235, 255},
	}
	radius = map[string][2]float64{"baby": {8, 7}, "child": {9, 9}, "teen": {9, 11}, "adult": {10, 11}, "elder": {10, 10}}
)

func Draw(l Look) *image.RGBA {
	sc, ok := scenes[l.Scene]
	if !ok || l.Mood == "dead" {
		return body(l, scene{})
	}
	l.Action = "scene"
	for _, p := range sc.props {
		if p.sprite == "phones" || p.sprite == "nightcap" {
			l.Hat = "" // one thing on the head at a time
		}
	}
	pet := body(l, sc)
	for i, p := range sc.props {
		if worn[p.sprite] { // moves with the pet
			if p.sprite == "nightcap" {
				p.y = capRow[l.Stage]
			}
			place(pet, p, i, l.Frame)
		}
	}
	img := shift(pet, sc.move, l.Frame)
	for i, p := range sc.props {
		if !worn[p.sprite] {
			place(img, p, i, l.Frame)
		}
	}
	return img
}

// body draws the pet itself, wearing the face of the scene.
func body(l Look, sc scene) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, Size, Size))
	set := func(x, y int, c color.RGBA) { img.SetRGBA(x, y, c) }
	beat := l.Frame / 20 % 2 // slow two-frame idle

	floorY := 29 // row the body rests on
	// blob: filled ellipse sitting on floorY, with a 1px outline
	blob := func(rx, ry float64, fill color.RGBA) (top int) {
		cy := float64(floorY) - ry
		inside := func(x, y int) bool {
			dy := (float64(y) - cy) / ry
			dx := (float64(x) - 15.5) / (rx * (1 + 0.16*min(dy, 0.3)))
			return dx*dx+dy*dy <= 1
		}
		for y := 0; y < Size; y++ {
			for x := 0; x < Size; x++ {
				if !inside(x, y) {
					continue
				}
				if inside(x-1, y) && inside(x+1, y) && inside(x, y-1) && inside(x, y+1) {
					c := fill
					dx, dy := (float64(x)-15.5)/rx, (float64(y)-cy)/ry
					if dx*dx+dy*dy > 0.55 && dx+dy > 0.45 { // shade the lower right
						c = shade(fill)
					}
					set(x, y, c)
				} else {
					set(x, y, ink)
				}
			}
		}
		return int(math.Ceil(cy - ry))
	}

	if l.Stage == "egg" {
		blob(9, 11, shellTint)
		for _, s := range [][2]int{{12, 13}, {19, 16}, {13, 22}, {20, 24}, {16, 10}} {
			for _, d := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				set(s[0]+d[0]+beat, s[1]+d[1], dot[""])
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
		fill = color.RGBA{185, 195, 165, 255}
	}
	if sc.move == "puff" && l.Frame/15%2 == 0 {
		rx, ry = rx+1.5, ry-1
	}
	switch {
	case l.Action == "held": // dangling in the air
		floorY = 27
	case l.Action == "land": // squash
		rx, ry = rx+2, ry-2
	}
	if l.Stage == "baby" {
		floorY -= 4 // sits up inside its shell
	}
	top := blob(rx, ry, fill)
	cy := int(float64(floorY) - ry)
	lift := [2]int{}
	if l.Action == "walk" {
		lift[beat] = 1
	}
	if l.Action == "held" {
		lift[l.Frame/10%2] = 1 // kicking
	}
	if l.Stage != "baby" {
		for i, x := range []int{15 - int(rx)/2 - 1, 15 + int(rx)/2} {
			for dx := 0; dx < 3; dx++ {
				set(x+dx, 29-lift[i], ink)
			}
		}
	}

	dots := func(c color.RGBA, x, y int, at ...[2]int) {
		for _, d := range at {
			set(x+d[0], y+d[1], c)
		}
	}
	spot := dot[l.Form]
	// stubby arms, and round spots clear of the face
	for _, side := range []int{15 - int(rx), 16 + int(rx)} {
		dots(ink, side, cy+2, [2]int{0, 0}, [2]int{0, 1}, [2]int{0, 2})
		dots(fill, side, cy+3, [2]int{0, 0})
	}
	elder := l.Stage == "elder"
	adult := l.Stage == "adult" || elder
	// young ones have round spots; each grown form has its own marks
	switch {
	case l.Stage == "baby":
	case adult && l.Form == "lumen": // sparkles
		for _, at := range [][2]int{{0, -7}, {-6, 6}, {6, 6}} {
			dots(spot, 15+at[0], cy+at[1], [2]int{0, 0}, [2]int{1, 0}, [2]int{0, -1}, [2]int{1, -1}, [2]int{-1, 0}, [2]int{2, 0}, [2]int{0, 1}, [2]int{1, 1})
		}
	case adult && l.Form == "moss": // a skirt of little leaves
		for _, x := range []int{8, 12, 16, 20} {
			dots(leaf, x, cy+6, [2]int{1, 0}, [2]int{2, 0})
			dots(spot, x, cy+6, [2]int{0, 1}, [2]int{1, 1}, [2]int{2, 1}, [2]int{3, 1}, [2]int{1, 2}, [2]int{2, 2})
		}
	case adult && l.Form == "grump": // tummy stripes at the sides
		for _, x := range []int{8, 21} {
			dots(spot, x, cy+6, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0}, [2]int{1, 2}, [2]int{2, 2})
		}
	default:
		for _, at := range [][2]int{{-3, -8}, {4, -7}, {-5, 5}, {4, 6}} {
			dots(spot, 15+at[0]*int(rx)/9, cy+at[1]*int(ry)/11, [2]int{0, 0}, [2]int{1, 0}, [2]int{-1, 1}, [2]int{0, 1}, [2]int{1, 1}, [2]int{2, 1}, [2]int{-1, 2}, [2]int{0, 2}, [2]int{1, 2}, [2]int{2, 2}, [2]int{0, 3}, [2]int{1, 3})
		}
	}
	// head toppers sit on the middle of the head; a hat takes their place
	switch {
	case l.Hat != "":
	case l.Form == "lumen": // a star
		dots(ink, 15, top, [2]int{0, -1}, [2]int{1, -1})
		dots(gold, 15, top-4, [2]int{0, -2}, [2]int{1, -2}, [2]int{0, -1}, [2]int{1, -1}, [2]int{-2, 0}, [2]int{-1, 0}, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0}, [2]int{3, 0},
			[2]int{-1, 1}, [2]int{0, 1}, [2]int{1, 1}, [2]int{2, 1}, [2]int{-1, 2}, [2]int{2, 2})
		dots(white, 15, top-4, [2]int{0, 0}, [2]int{1, 0})
	case l.Form == "moss": // two round leaves
		dots(ink, 15, top, [2]int{0, -1}, [2]int{1, -1}, [2]int{0, -2}, [2]int{1, -2})
		for _, side := range []int{-1, 1} {
			x := 15 + (side+1)/2 // mirror about the middle
			for _, d := range [][2]int{{1, -2}, {2, -2}, {3, -2}, {1, -3}, {2, -3}, {3, -3}, {4, -3}, {2, -4}, {3, -4}, {4, -4}} {
				set(x+side*d[0], top+d[1], leaf)
			}
		}
	case l.Form == "grump": // two little horns
		for _, side := range []int{-1, 1} {
			x := 15 + (side+1)/2
			for _, d := range [][2]int{{4, 1}, {5, 1}, {6, 1}, {5, 0}, {6, 0}, {6, -1}} {
				set(x+side*d[0], top+d[1], spot)
			}
			for _, d := range [][2]int{{3, 0}, {4, 0}, {4, -1}, {5, -1}, {5, -2}, {6, -2}, {7, -1}, {7, 0}, {7, 1}} {
				set(x+side*d[0], top+d[1], ink)
			}
		}
	case l.Stage == "child": // wears a bit of shell instead
	default: // one soft curl
		dots(ink, 15, top, [2]int{0, -1}, [2]int{0, -2}, [2]int{1, -3}, [2]int{2, -3}, [2]int{3, -2})
	}
	dots(white, 15-int(rx)/2, cy-int(ry)/2-1, [2]int{0, 0}, [2]int{1, 0}, [2]int{0, 1})

	// face: big low eyes and rosy cheeks
	switch sc.eyes {
	case "left":
		l.Gaze = -1
	case "right":
		l.Gaze = 1
	}
	if l.Stage == "elder" && sc.eyes == "joy" {
		sc.eyes = "closed" // ^ ^ inside spectacles reads as dizzy
	}
	lx, rxe, ey := 10+l.Gaze, 19+l.Gaze, cy-1
	blink := l.Frame%150 < 8
	for _, x := range []int{lx, rxe} {
		switch {
		case sc.eyes == "closed":
			dots(ink, x, ey+2, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0})
		case sc.eyes == "joy": // ^ ^
			dots(ink, x, ey+1, [2]int{0, 1}, [2]int{1, 0}, [2]int{2, 1})
		case sc.eyes == "dizzy":
			dots(ink, x, ey, [2]int{0, 0}, [2]int{2, 0}, [2]int{1, 1}, [2]int{0, 2}, [2]int{2, 2})
		case sc.eyes == "cry": // squeezed shut, with streams
			dots(ink, x, ey+1, [2]int{0, 0}, [2]int{1, 1}, [2]int{2, 0})
			for dy := 3; dy < 9; dy++ {
				c := palette['u']
				if (dy+l.Frame/4)%3 == 0 {
					c = white
				}
				dots(c, x, ey+dy, [2]int{0, 0}, [2]int{1, 0})
			}
		case sc.eyes == "" && (l.Mood == "sleep" || l.Action == "yawn" || blink && l.Action != "held"):
			if l.Mood == "sleep" { // lashes down: a soft u
				dots(ink, x, ey+2, [2]int{-1, -1}, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0}, [2]int{3, -1})
			} else {
				dots(ink, x, ey+2, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0})
			}
		case sc.eyes == "" && l.Mood == "sick":
			dots(ink, x, ey, [2]int{0, 0}, [2]int{1, 1}, [2]int{2, 2})
		default:
			for dy := range 4 { // tall oval with a big and a small glint
				dots(ink, x, ey+dy, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0})
			}
			dots(white, x, ey, [2]int{0, 0}, [2]int{1, 0}, [2]int{0, 1}, [2]int{1, 1}, [2]int{2, 3})
			switch sc.eyes {
			case "teary": // welling up
				dots(palette['u'], x, ey+3, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0}, [2]int{0, 1})
			case "wide":
				dots(ink, x, ey-1, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0})
			case "angry":
				inner := 2
				if x == rxe {
					inner = 0
				}
				dots(ink, x, ey-2, [2]int{1, 0}, [2]int{inner, 1}, [2]int{2 - inner, -1})
			}
		}
	}
	cheek := ey + 4
	if elder {
		cheek++ // under the spectacles
	}
	dots(blush, lx-1, cheek, [2]int{0, 0}, [2]int{1, 0})
	dots(blush, rxe+2, cheek, [2]int{0, 0}, [2]int{1, 0})
	my := ey + 4
	switch l.Mood {
	case "happy": // open smile
		dots(ink, 14, my, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0}, [2]int{3, 0})
		dots(pink, 15, my+1, [2]int{0, 0}, [2]int{1, 0})
	case "sad", "sick":
		dots(ink, 14, my, [2]int{0, 1}, [2]int{1, 0}, [2]int{2, 0}, [2]int{3, 1})
	default: // small smile
		dots(ink, 14, my, [2]int{0, 0}, [2]int{1, 1}, [2]int{2, 1}, [2]int{3, 0})
	}
	if sc.mouth != "" {
		for y := my - 1; y <= my+2; y++ {
			for x := 13; x <= 18; x++ {
				set(x, y, fill)
			}
		}
	}
	switch sc.mouth {
	case "open":
		dots(ink, 14, my, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0}, [2]int{3, 0}, [2]int{0, 1}, [2]int{3, 1}, [2]int{1, 2}, [2]int{2, 2})
		dots(pink, 15, my+1, [2]int{0, 0}, [2]int{1, 0})
	case "o":
		dots(ink, 15, my, [2]int{0, 0}, [2]int{1, 0}, [2]int{0, 1}, [2]int{1, 1})
	case "tongue":
		dots(ink, 14, my, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0}, [2]int{3, 0})
		dots(pink, 16, my+1, [2]int{0, 0}, [2]int{1, 0}, [2]int{0, 1}, [2]int{1, 1})
	case "chew":
		if l.Frame/8%2 == 0 {
			dots(ink, 15, my, [2]int{0, 0}, [2]int{1, 0}, [2]int{0, 1}, [2]int{1, 1})
		} else {
			dots(ink, 14, my, [2]int{1, 0}, [2]int{2, 0})
		}
	case "pout":
		dots(ink, 15, my, [2]int{0, 0}, [2]int{1, 0})
		dots(blush, lx-1, cheek, [2]int{0, -1}, [2]int{1, -1}, [2]int{2, 0})
		dots(blush, rxe+2, cheek, [2]int{0, -1}, [2]int{1, -1}, [2]int{-1, 0})
	case "flat":
		dots(ink, 14, my, [2]int{0, 1}, [2]int{1, 0}, [2]int{2, 0}, [2]int{3, 1})
	case "grin":
		dots(ink, 14, my, [2]int{0, 0}, [2]int{1, 1}, [2]int{2, 1}, [2]int{3, 0})
	}
	if adult && l.Form == "grump" && sc.eyes == "" {
		// cross little brows and one fang
		dots(ink, lx, ey-3, [2]int{0, 0}, [2]int{1, 1}, [2]int{2, 1})
		dots(ink, rxe, ey-3, [2]int{2, 0}, [2]int{1, 1}, [2]int{0, 1})
		if l.Mood != "sad" && l.Mood != "sick" {
			dots(white, 16, my+2, [2]int{0, 0}, [2]int{0, 1})
		}
	}
	switch l.Action {
	case "yawn", "held": // open mouth
		for y := my - 1; y <= my+2; y++ {
			for x := 14; x <= 17; x++ {
				set(x, y, fill)
			}
		}
		dots(ink, 15, my, [2]int{0, 0}, [2]int{1, 0}, [2]int{0, 1}, [2]int{1, 1})
		if l.Action == "yawn" {
			dots(pink, 15, my+2, [2]int{0, 0}, [2]int{1, 0})
		}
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
	if elder {
		brow := ey - 3
		if l.Form == "grump" {
			brow-- // above the cross ones
		}
		gilt := color.RGBA{190, 130, 40, 255}
		for _, x := range []int{lx, rxe} {
			dots(white, x, brow, [2]int{-1, 1}, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0}, [2]int{3, 1})
			dots(gilt, x, ey, [2]int{0, -1}, [2]int{1, -1}, [2]int{2, -1}, [2]int{-1, 0}, [2]int{-1, 1}, [2]int{-1, 2}, [2]int{-1, 3},
				[2]int{3, 0}, [2]int{3, 1}, [2]int{3, 2}, [2]int{3, 3}, [2]int{0, 4}, [2]int{1, 4}, [2]int{2, 4})
		}
		dots(gilt, lx+4, ey+1, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0}, [2]int{3, 0})
		// white tufts at the sides of the head
		for _, side := range []int{-1, 1} {
			x := 15 + (side+1)/2
			for _, d := range [][2]int{{8, -4}, {9, -4}, {9, -3}, {10, -3}, {11, -3}, {9, -2}, {10, -2}, {10, -1}, {11, -1}} {
				set(x+side*d[0], cy+d[1], white)
			}
		}
		if l.Action == "" { // walking stick
			for y := cy + 3; y <= 29; y++ {
				set(28, y, brown)
				set(29, y, ink)
			}
			dots(brown, 26, cy+2, [2]int{0, 0}, [2]int{1, -1}, [2]int{2, 0})
			dots(ink, 26, cy+2, [2]int{1, -2}, [2]int{3, 0}, [2]int{0, 1})
		}
	}
	// the hatchling's shell: a cup for the baby, a cap for the child
	shell := func(cx, cy, rx, ry float64, keep func(x, y int) bool) {
		inside := func(x, y int) bool {
			dx, dy := (float64(x)-cx)/rx, (float64(y)-cy)/ry
			return dx*dx+dy*dy <= 1 && keep(x, y)
		}
		for y := 0; y < Size; y++ {
			for x := 0; x < Size; x++ {
				switch {
				case !inside(x, y):
				case inside(x-1, y) && inside(x+1, y) && inside(x, y-1) && inside(x, y+1):
					set(x, y, shellTint)
				default:
					set(x, y, ink)
				}
			}
		}
	}
	jag := []int{0, 0, 1, 1, 1, 0} // rounded scallops, no sharp points
	switch {
	case l.Stage == "baby":
		edge := floorY - 2
		shell(15.5, float64(edge), 9, float64(29-edge)+0.4, func(x, y int) bool { return y >= edge+jag[x%6] })
		dots(dot[""], 11, 27, [2]int{0, 0}, [2]int{1, 0}, [2]int{0, 1})
		dots(dot[""], 19, 26, [2]int{0, 0}, [2]int{1, 0}, [2]int{1, 1})
	case l.Stage == "child" && l.Hat == "":
		shell(15.5, float64(top)+1, 5.5, 4, func(x, y int) bool { return y <= top+1-jag[x%6] })
		dots(dot[""], 15, top-2, [2]int{0, 0}, [2]int{1, 0})
	}

	// earned hats, centred between columns 15 and 16
	mirror := func(c color.RGBA, y int, from ...int) { // columns counted out from the middle
		for _, n := range from {
			set(15-n, y, c)
			set(16+n, y, c)
		}
	}
	switch l.Hat {
	case "santa":
		red := palette['r']
		mirror(red, top-3, 0, 1)
		mirror(red, top-2, 0, 1, 2)
		mirror(red, top-1, 0, 1, 2, 3)
		mirror(white, top, 0, 1, 2, 3, 4, 5)
		mirror(ink, top+1, 0, 1, 2, 3, 4, 5)
		dots(white, 18, top-4, [2]int{0, 0}, [2]int{1, 0}, [2]int{0, 1}, [2]int{1, 1})
	case "bow":
		for row := range 4 {
			mirror(pink, top-2+row, 2, 3, 4)
			mirror(ink, top-2+row, 5)
		}
		mirror(ink, top-3, 2, 3, 4)
		mirror(ink, top+2, 2, 3, 4)
		mirror(pink, top-1, 1)
		mirror(pink, top, 1)
		mirror(white, top-1, 0)
		mirror(white, top, 0)
		mirror(ink, top-2, 0, 1)
		mirror(ink, top+1, 0, 1)
	case "cap":
		blue := color.RGBA{80, 140, 235, 255}
		mirror(blue, top-2, 0, 1, 2)
		mirror(blue, top-1, 0, 1, 2, 3)
		mirror(blue, top, 0, 1, 2, 3, 4)
		mirror(ink, top+1, 0, 1, 2, 3, 4, 5)
		mirror(white, top-3, 0)
	case "crown":
		mirror(gold, top-1, 0, 1, 2, 3, 4)
		mirror(gold, top-2, 0, 1, 2, 3, 4)
		mirror(gold, top-3, 0, 4)
		mirror(gold, top-4, 0, 4)
		mirror(ink, top, 0, 1, 2, 3, 4)
		mirror(pink, top-2, 0)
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

// Rim puts a soft light edge around everything drawn, so the dark outline
// still shows on a dark desktop.
func Rim(img *image.RGBA) *image.RGBA {
	solid := func(x, y int) bool { return image.Pt(x, y).In(img.Rect) && img.RGBAAt(x, y).A == 255 }
	for y := range img.Rect.Dy() {
		for x := range img.Rect.Dx() {
			if img.RGBAAt(x, y).A == 0 && (solid(x-1, y) || solid(x+1, y) || solid(x, y-1) || solid(x, y+1)) {
				img.SetRGBA(x, y, color.RGBA{170, 165, 190, 190})
			}
		}
	}
	return img
}

func shade(c color.RGBA) color.RGBA {
	return color.RGBA{uint8(int(c.R) * 85 / 100), uint8(int(c.G) * 80 / 100), uint8(int(c.B) * 85 / 100), c.A}
}
