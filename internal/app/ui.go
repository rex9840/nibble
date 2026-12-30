package app

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image"
	"image/color"
	"nibble/internal/art"
	"nibble/internal/pet"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

var (
	face   = text.NewGoXFace(basicfont.Face7x13)
	night  = color.RGBA{34, 28, 58, 255}
	plum   = color.RGBA{66, 56, 104, 255}
	lilac  = color.RGBA{150, 138, 214, 255}
	paper  = color.RGBA{244, 240, 255, 255}
	sunny  = color.RGBA{255, 214, 80, 255}
	rosy   = color.RGBA{255, 110, 140, 255}
	shadow = color.RGBA{0, 0, 0, 60}
)

const (
	pad      = 8
	btnH     = 17
	btnW     = (openW - 2*pad - 4) / 2
	menuTop  = 0
	menuH    = 237
	btnTop   = menuTop + 80
	diaryMax = 9 // text lines
)

// button is where menu item i sits; drawing and clicking share it.
func button(i int) image.Rectangle {
	x, y := pad+i%2*(btnW+4), btnTop+i/2*(btnH+2)
	return image.Rect(x, y, x+btnW, y+btnH)
}

// backRect is the way back to the menu from a page, in its bottom right corner.
var backRect = image.Rect(openW-39, menuH-25, openW-7, menuH-8)

func drawBack(s *ebiten.Image) {
	bg, ink := plum, paper
	if mx, my := ebiten.CursorPosition(); (image.Point{mx, my}).In(backRect) {
		bg, ink = lilac, night
	}
	card(s, backRect.Min.X, backRect.Min.Y, backRect.Dx(), backRect.Dy(), lilac, bg)
	write(s, "back", backRect.Min.X+2, backRect.Min.Y+2, ink)
}

// wrap breaks s into lines of at most cols characters, on word boundaries.
func wrap(s string, cols int) []string {
	var lines []string
	line := ""
	for _, w := range strings.Fields(s) {
		switch {
		case line == "":
			line = w
		case len(line)+1+len(w) <= cols:
			line += " " + w
		default:
			lines, line = append(lines, line), w
		}
		for len(line) > cols {
			lines, line = append(lines, line[:cols]), line[cols:]
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

func write(s *ebiten.Image, str string, x, y int, c color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c)
	text.Draw(s, str, face, op)
}

func box(s *ebiten.Image, x, y, w, h int, c color.RGBA) {
	vector.DrawFilledRect(s, float32(x), float32(y), float32(w), float32(h), c, false)
}

// card is a box with cut pixel corners and a border.
func card(s *ebiten.Image, x, y, w, h int, border, fill color.RGBA) {
	box(s, x+2, y, w-4, h, border)
	box(s, x, y+2, w, h-4, border)
	box(s, x+2, y+2, w-4, h-4, fill)
}

func (g *game) drawMenu(s *ebiten.Image) {
	p := g.p
	card(s, 2, menuTop, openW-4, menuH-2, lilac, night)
	title := fmt.Sprintf("%s the %s", p.Called(), p.StageName())
	if g.focus.phase == "focus" { // counts up: less stressful than a countdown
		title = fmt.Sprintf("focused %d min", int(time.Since(g.focus.start).Minutes()))
	}
	if g.panel == "options" {
		title = "options"
	}
	if 7*len(title) > openW-3*pad-7*len("day 28") {
		title = p.Called() // a long name keeps clear of the day
	}
	write(s, title, pad, menuTop+4, sunny)
	stats := []float64{p.Food, p.Happy, p.Energy, p.Clean, p.Health}
	if p.Plain {
		stats = nil
	} else {
		_, n := pet.Date(p.Age)
		day := fmt.Sprintf("day %d", n)
		write(s, day, openW-pad-7*len(day), menuTop+4, lilac)
	}

	for i, v := range stats {
		y := menuTop + 19 + i*11
		write(s, []string{"food", "joy", "rest", "clean", "health"}[i], pad, y, paper)
		fill := sunny
		if v < 30 {
			fill = rosy
		}
		box(s, 54, y+4, openW-pad-54, 6, plum)
		box(s, 54, y+4, int(v/100*float64(openW-pad-54)), 6, fill)
	}

	mx, my := ebiten.CursorPosition()
	for i, item := range g.items() {
		r := button(i)
		bg, ink := plum, paper
		if (image.Point{mx, my}).In(r) {
			bg, ink = lilac, night
		}
		label := item
		if g.sure == item && g.frame-g.sureAt < 5*60 {
			label, bg, ink = "sure?", rosy, night
		}
		card(s, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), bg, bg)
		write(s, label, r.Min.X+(r.Dx()-7*len(label))/2, r.Min.Y+2, ink)
	}
}

func (g *game) drawDiary(s *ebiten.Image) {
	type line struct {
		text string
		c    color.RGBA
	}
	var lines []line
	g.older = false
	// newest entries first, so the latest is never cut off
	for i := len(g.p.Log) - 1 - g.scroll; i >= 0; i-- {
		e := g.p.Log[i]
		month, n := pet.Date(e.Age)
		entry := []line{{fmt.Sprintf("%s %d", month, n), sunny}}
		for _, t := range wrap(e.Text, 22) {
			entry = append(entry, line{t, paper})
		}
		if len(lines)+len(entry) > diaryMax {
			g.older = true
			break
		}
		lines = append(lines, entry...)
	}
	h := diaryMax*13 + 28 + backRect.Dy() + 4 // room for the back button
	y := menuH - h
	card(s, 2, y, openW-4, h-2, lilac, night)
	title := "~ diary ~"
	if g.scroll > 0 || g.older {
		title = "diary: scroll"
	}
	write(s, title, (openW-7*len(title))/2, y+5, lilac)
	for i, l := range lines {
		write(s, l.text, pad+2, y+21+i*13, l.c)
	}
}

// drawCalendar shows the pet's month: today in gold, special days in pink.
func (g *game) drawCalendar(s *ebiten.Image) {
	const cw, ch, h = 23, 17, 140
	month, today := pet.Date(g.p.Age)
	y := menuH - h
	card(s, 2, y, openW-4, h-2, lilac, night)
	title := month + " (1 day = 1h)"
	write(s, title, (openW-7*len(title))/2, y+5, lilac)
	for d := 1; d <= pet.MonthDays; d++ {
		cx, cy := 9+(d-1)%7*cw, y+23+(d-1)/7*ch
		bg, ink := plum, paper
		switch {
		case d == today:
			bg, ink = sunny, night
		case pet.Specials[d] != "":
			bg, ink = rosy, night
		}
		card(s, cx, cy, cw-2, ch-2, bg, bg)
		n := fmt.Sprint(d)
		write(s, n, cx+(cw-2-7*len(n))/2, cy+1, ink)
	}
	name, in := pet.NextSpecial(today)
	when := "today:"
	if in > 0 {
		when = fmt.Sprintf("in %d hours:", in)
	}
	if in == 1 {
		when = "in 1 hour:"
	}
	write(s, "pink: party", openW-pad-77, y+96, rosy)
	write(s, when, pad, y+96, sunny)
	write(s, name, pad, y+112, paper)
}

// onPet reports whether the mouse is over the pet in a w x h window.
func onPet(w, h int) bool {
	mx, my := ebiten.CursorPosition()
	return (image.Point{mx, my}).In(image.Rect((w-petW)/2, h-petW, (w+petW)/2, h))
}

// bubble says what Nibble wants most.
func (g *game) drawBubble(s *ebiten.Image) {
	p, say := g.p, ""
	switch {
	case g.focus.phase == "focus":
	case p.Dead && p.Age >= pet.Lifespan:
		say = "a full life"
	case p.Dead:
		say = "faded away"
	case p.Stage == 0 && g.frame < 10*60:
		say = []string{"right-click me", "or hold me"}[g.frame/150%2]
	case g.focus.phase == "break":
		say = "break time!"
	case p.Dead || p.Asleep || p.Stage == 0 || p.NoMoods || time.Now().Before(g.focus.calm):
	case p.Sick:
		say = "achoo..."
	case p.Food < 30:
		say = "hungry!"
	case p.Clean < 40:
		say = "eww, mess"
	case p.Happy < 30:
		say = "play with me"
	}
	// with the mouse on it and nothing to ask for, it tells what it is up to
	if say == "" && g.focus.phase != "focus" && onPet(g.w, g.h) {
		say = art.Doing[g.showing]
	}
	if g.frame < g.saidUntil {
		say = g.said
	}
	// say the three things can be clicked: after announcing the day, and
	// whenever the mouse is on the pet
	if name, _ := g.special(); name != "" {
		announced := g.frame < g.saidUntil && g.said == name+"!" && g.saidUntil-g.frame < showFor/2
		if announced || onPet(g.w, g.h) {
			say = "click them!"
		}
	}
	if say == "" {
		return
	}
	w := 7*len(say) + 14
	x, y := (g.w-w)/2, 2
	card(s, x, y, w, 19, night, paper)
	box(s, g.w/2-3, y+19, 6, 2, night)
	write(s, say, x+7, y+3, night)
}

var (
	okRect     = image.Rect(pad, 42, pad+60, 42+btnH)
	cancelRect = image.Rect(pad+68, 42, pad+68+60, 42+btnH)
)

// updateName takes typing: Enter or ok keeps the name, Esc or cancel drops it.
func (g *game) updateName() {
	g.typed = pet.CleanName(string(ebiten.AppendInputChars([]rune(g.typed))))
	// Backspace repeats when held.
	if d := inpututil.KeyPressDuration(ebiten.KeyBackspace); g.typed != "" && (d == 1 || d > 30 && d%4 == 0) {
		g.typed = g.typed[:len(g.typed)-1]
	}
	x, y := ebiten.CursorPosition()
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && g.frame-g.changedAt > 24
	switch at := (image.Point{X: x, Y: y}); {
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) || click && at.In(okRect):
		g.p.Name = strings.TrimSpace(g.typed)
		g.save()
		g.panel = ""
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) || click && at.In(cancelRect):
		g.panel = ""
	}
}

func (g *game) drawName(s *ebiten.Image) {
	card(s, 0, menuTop, openW, 66, lilac, night)
	write(s, "new name:", pad, menuTop+4, sunny)
	write(s, g.typed+"_", pad, menuTop+22, paper)
	for i, r := range []image.Rectangle{okRect, cancelRect} {
		label := []string{"ok", "cancel"}[i]
		card(s, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), plum, plum)
		write(s, label, r.Min.X+(r.Dx()-7*len(label))/2, r.Min.Y+2, paper)
	}
}

// drawPlain is the whole window in plain-timer mode: no pet.
func (g *game) drawPlain(s *ebiten.Image) {
	say := "click: focus"
	if g.frame/180%2 == 1 {
		say = "right: menu"
	}
	switch g.focus.phase {
	case "focus":
		say = fmt.Sprintf("%d min", int(time.Since(g.focus.start).Minutes()))
	case "break":
		say = "break time!"
	}
	if g.frame < g.saidUntil {
		say = g.said
	}
	card(s, 0, 0, g.w, g.h, lilac, night)
	write(s, say, (g.w-7*len(say))/2, 7, paper)
}

// drawHearts floats three pixel hearts up after a pat or a treat.
func (g *game) drawHearts(s *ebiten.Image) {
	left := g.happyUntil - g.frame
	if left <= 0 || g.p.Dead || g.panel != "" || g.focus.phase == "focus" {
		return
	}
	for i, x := range []int{8, g.w/2 - 7, g.w - 22} {
		y := g.h - petW + 6 + (left+i*17)%40
		for row, bits := range []string{"0110110", "1111111", "1111111", "0111110", "0011100", "0001000"} {
			for col, b := range bits {
				if b == '1' {
					box(s, x+col*2, y+row*2, 2, 2, rosy)
				}
			}
		}
	}
}
