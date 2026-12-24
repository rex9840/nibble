// Nibble: a pixel desktop pet and focus buddy. Right-click for the menu.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"nibble/art"
	"nibble/pet"
)

const (
	scale  = 3
	petW   = art.Size * scale
	smallW = 112
	smallH = petW + 24 // room for the speech bubble
	openW  = 180
	openH  = petW + menuH
	floor  = 48 // gap above the screen bottom for a dock
	rate   = 44100
)

type game struct {
	p          *pet.Pet
	path       string
	speed      float64
	skin       *skin
	focus      timer
	sound      *audio.Context
	last       time.Time
	frame      int
	panel      string // "", "menu", "diary"
	w, h       int
	mute       bool
	dragging   bool
	moved      bool
	grabX      int
	grabY      int
	fall       int
	dir        int
	action     string // eat, play
	actionEnd  int
	happyUntil int
	logged     int
}

func (g *game) beep(freqs ...float64) {
	if g.mute {
		return
	}
	var buf []byte
	for _, f := range freqs {
		for i := 0; i < rate/14; i++ {
			v := int16(1200)
			if int(float64(i)*f*2/rate)%2 == 1 {
				v = -v
			}
			buf = append(buf, byte(v), byte(v>>8), byte(v), byte(v>>8))
		}
	}
	g.sound.NewPlayerFromBytes(buf).Play()
}

func (g *game) save() {
	g.p.LastSeen = time.Now().Unix()
	b, err := json.Marshal(g.p)
	if err == nil {
		err = os.WriteFile(g.path+".tmp", b, 0o600)
	}
	if err == nil {
		err = os.Rename(g.path+".tmp", g.path)
	}
	if err != nil {
		log.Println("save:", err)
	}
}

func onOff(label string, on bool) string {
	if on {
		return label + " on"
	}
	return label + " off"
}

func (g *game) items() []string {
	sound := onOff("sound", !g.mute)
	switch {
	case g.focus.phase == "focus":
		return []string{"stop focus", sound, "diary", "quit"}
	case g.p.Dead:
		return []string{"new egg", "diary", sound, "quit"}
	}
	nap := "sleep"
	if g.p.Asleep {
		nap = "wake"
	}
	items := []string{"focus", "feed", "play", "clean", "medicine", nap, "diary", sound, onOff("harsh", g.p.Harsh), "quit"}
	if g.focus.phase == "break" {
		items[0] = "snooze"
	}
	return items
}

// choose runs a menu item and reports whether the app should quit.
func (g *game) choose(item string) bool {
	switch {
	case item == "quit":
		return true
	case item == "diary":
		g.panel = "diary"
		return false
	case strings.HasPrefix(item, "sound"):
		g.mute = !g.mute
		return false
	case strings.HasPrefix(item, "harsh"):
		g.p.Harsh = !g.p.Harsh
		return false
	case item == "focus":
		g.focus.begin(time.Now())
		g.action = ""
	case item == "stop focus":
		g.focus.stop()
	case item == "snooze":
		g.focus.snooze(time.Now())
	case item == "new egg":
		harsh := g.p.Harsh
		g.p, g.logged = pet.New(g.p.Generation+1, g.p.Heir()), 0
		g.p.Harsh = harsh
	default:
		if item == "wake" {
			item = "sleep"
		}
		if !g.p.Do(item) {
			g.beep(180)
			return false
		}
		if item == "feed" {
			g.action, g.actionEnd = "eat", g.frame+120
		} else if item == "play" {
			g.action, g.actionEnd = "play", g.frame+240
		}
		g.happyUntil = g.frame + 90
		g.beep(523, 659, 784)
	}
	g.panel = ""
	g.save()
	return false
}

// resize fits the window to what is shown, keeping the pet where it is.
func (g *game) resize() {
	w, h := smallW, smallH
	if g.panel != "" {
		w, h = openW, openH
	}
	if w == g.w && h == g.h {
		return
	}
	x, y := ebiten.WindowPosition()
	ebiten.SetWindowSize(w, h)
	mw, _ := ebiten.Monitor().Size()
	ebiten.SetWindowPosition(max(0, min(mw-w, x+(g.w-w)/2)), max(0, y+g.h-h))
	g.w, g.h = w, h
}

func (g *game) Update() error {
	now := time.Now()
	g.p.Focusing = g.focus.phase == "focus"
	g.p.Advance(now.Sub(g.last).Seconds()*g.speed, false)
	g.last = now
	g.frame++
	if g.frame > g.actionEnd {
		g.action = ""
	}

	if event, treat := g.focus.tick(now); event == "break" {
		g.p.Focusing = false
		if treat {
			g.p.Reward()
			g.action, g.actionEnd = "eat", g.frame+180
		}
		g.logged = len(g.p.Log) // one chime, not two
		g.beep(523, 659, 784, 1047)
		g.save()
	}
	if len(g.p.Log) > g.logged && g.focus.phase != "focus" {
		g.beep(392, 523, 392, 659)
		g.logged = len(g.p.Log)
		g.save()
	}
	if g.frame%600 == 0 {
		g.save()
	}

	x, y := ebiten.CursorPosition()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		if g.panel == "" {
			g.panel = "menu"
		} else {
			g.panel = ""
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		switch {
		case g.panel == "diary":
			g.panel = ""
		case y >= g.h-petW:
			g.dragging, g.moved, g.grabX, g.grabY, g.fall = true, false, x, y, 0
		case g.panel == "menu":
			for i, item := range g.items() {
				if (image.Point{X: x, Y: y}).In(button(i)) {
					if g.choose(item) {
						g.save()
						return ebiten.Termination
					}
					break
				}
			}
		}
	}

	wx, wy := ebiten.WindowPosition()
	mw, mh := ebiten.Monitor().Size()
	ground := mh - g.h - floor
	switch {
	case g.dragging:
		if dx, dy := x-g.grabX, y-g.grabY; dx != 0 || dy != 0 {
			ebiten.SetWindowPosition(wx+dx, wy+dy)
			g.moved = true
		}
		if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
			g.dragging = false
			if !g.moved && g.focus.phase != "focus" && g.p.Stage > 0 && !g.p.Dead { // a click is a pat
				g.happyUntil = g.frame + 60
				g.beep(880)
			}
		}
	case g.panel == "" && wy < ground: // dropped: fall to the floor
		g.fall++
		ebiten.SetWindowPosition(wx, min(ground, wy+g.fall))
	case g.strolling() && g.frame%3 == 0:
		g.fall = 0
		if wx <= 0 {
			g.dir = 1
		} else if wx >= mw-g.w {
			g.dir = -1
		}
		ebiten.SetWindowPosition(wx+g.dir, wy)
	default:
		g.fall = 0
	}
	g.resize()
	return nil
}

// strolling: during a break, and otherwise for 3s in every 30s. Never during focus.
func (g *game) strolling() bool {
	p := g.p
	if g.panel != "" || g.focus.phase == "focus" || g.action != "" || p.Stage == 0 || p.Dead || p.Asleep || p.Sick {
		return false
	}
	return g.focus.phase == "break" || g.frame%1800 >= 1620
}

func (g *game) mood() string {
	p := g.p
	switch {
	case p.Dead:
		return "dead"
	case p.Asleep:
		return "sleep"
	case g.focus.phase == "focus":
		return "" // calm and still
	case p.Sick:
		return "sick"
	case g.frame < g.happyUntil:
		return "happy"
	case p.Food < 30 || p.Happy < 30 || p.Clean < 30:
		return "sad"
	case p.Happy > 70:
		return "happy"
	}
	return ""
}

func (g *game) picture() *image.RGBA {
	p, mood, action, tick := g.p, g.mood(), g.action, g.frame
	if action == "" && g.strolling() {
		action = "walk"
	}
	if g.focus.phase == "focus" {
		tick = 20 // frozen: no blinking or breathing while you work
	}
	if g.skin != nil {
		name := action
		if name == "" {
			name = mood
		}
		return g.skin.frame(p.StageName(), name, tick)
	}
	return art.Draw(art.Look{Stage: p.StageName(), Form: p.Form, Mood: mood, Frame: tick,
		Dirty: !p.Dead && p.Clean < 40, Action: action})
}

func (g *game) Draw(screen *ebiten.Image) {
	img := ebiten.NewImageFromImage(g.picture())
	defer img.Deallocate()
	top := g.h - petW
	box(screen, g.w/2-26, g.h-6, 52, 4, shadow)
	op := &ebiten.DrawImageOptions{}
	k := float64(petW) / float64(img.Bounds().Dx())
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(float64(g.w-petW)/2, float64(top))
	screen.DrawImage(img, op)
	g.drawHearts(screen)

	switch g.panel {
	case "menu":
		g.drawMenu(screen)
	case "diary":
		g.drawDiary(screen)
	default:
		g.drawBubble(screen)
	}
}

func (g *game) Layout(int, int) (int, int) { return g.w, g.h }

// load reads the save file; a missing one starts a new egg.
func load(path string) (*pet.Pet, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return pet.New(1, ""), nil
	} else if err != nil {
		return nil, err
	}
	p := &pet.Pet{}
	if err := json.Unmarshal(b, p); err != nil {
		return nil, fmt.Errorf("save file %s is damaged: %w", path, err)
	}
	if p.Stage < 0 || p.Stage >= len(pet.Stages) {
		return nil, fmt.Errorf("save file %s has bad stage %d", path, p.Stage)
	}
	return p, nil
}

func main() {
	fast := flag.Bool("fast", false, "whole life in 10 minutes (separate save)")
	focusMin := flag.Float64("focus", 25, "focus session, minutes")
	breakMin := flag.Float64("break", 5, "break, minutes")
	skinDir := flag.String("skin", "", "folder with sheet.png and skin.json")
	flag.Parse()
	if *focusMin <= 0 || *breakMin <= 0 {
		log.Fatal("-focus and -break must be above 0")
	}

	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	dir = filepath.Join(dir, "nibble")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		log.Fatal(err)
	}
	minutes := func(m float64) time.Duration { return time.Duration(m * float64(time.Minute)) }
	g := &game{speed: 1, path: filepath.Join(dir, "save.json"), dir: -1, w: smallW, h: smallH,
		focus: timer{focusFor: minutes(*focusMin), restFor: minutes(*breakMin), snoozeFor: minutes(5)},
		sound: audio.NewContext(rate), last: time.Now()}
	if *fast {
		g.speed, g.path = pet.FastScale, filepath.Join(dir, "fast.json")
	}
	if *skinDir != "" {
		if g.skin, err = loadSkin(*skinDir); err != nil {
			log.Fatal(err)
		}
	}
	if g.p, err = load(g.path); err != nil {
		log.Fatal(err)
	}
	if g.p.LastSeen > 0 {
		g.p.Advance(float64(time.Now().Unix()-g.p.LastSeen)*g.speed, true)
	}
	g.logged = len(g.p.Log)
	g.save()

	ebiten.SetWindowTitle("Nibble")
	ebiten.SetWindowSize(g.w, g.h)
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)
	ebiten.SetRunnableOnUnfocused(true)
	width, height := ebiten.Monitor().Size()
	ebiten.SetWindowPosition(width-openW-40, height-g.h-floor)
	if err := ebiten.RunGameWithOptions(g, &ebiten.RunGameOptions{ScreenTransparent: true, InitUnfocused: true}); err != nil {
		log.Fatal(err)
	}
	g.save()
}
