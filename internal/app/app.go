// Package app is Nibble's window, menus and timers.
package app

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"nibble/internal/art"
	"nibble/internal/pet"
)

const (
	scale  = 3
	petW   = art.Size * scale
	smallW = 112
	plainH = 28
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
	panel      string // "", "menu", "options", "diary", "name"
	fetch      *fetch
	ghost      bool // click-through: focus and break repeat by themselves
	w, h       int
	dragging   bool
	moved      bool
	grabX      int
	grabY      int
	fall       int
	dir        int
	action     string // eat, play, or the activity being performed
	actionEnd  int
	scene      string // which performance of it
	sceneStart int
	recent     string // the last one picked, so it is not repeated
	touched    int    // frame of the last click
	pats       int    // pats in a row
	pattedAt   int
	wasAsleep  bool
	popDay     string // the special day whose things are being popped
	popped     [3]bool
	offer      string // the special day on offer, its number and when it opened
	offerDay   int
	offerSince int
	happyUntil int
	landUntil  int    // squash after a drop
	typed      string // the name being typed
	said       string // why the last action was refused
	saidUntil  int
	logged     int
	updated    chan string // answer from a running update
}

func (g *game) beep(freqs ...float64) {
	if g.p.Mute {
		return
	}
	var buf []byte
	for _, f := range freqs {
		for i := 0; i < rate/14; i++ {
			v := int16(1200)
			if f == 0 {
				v = 0
			}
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
	if g.panel == "options" {
		return []string{onOff("sound", !g.p.Mute), onOff("moods", !g.p.NoMoods), onOff("harsh", g.p.Harsh), onOff("plain", g.p.Plain), onOff("hat", !g.p.NoHat), onOff("extras", !g.p.NoSurprises), "rename", "update", "back"}
	}
	focus := "focus"
	switch g.focus.phase {
	case "focus":
		return []string{"stop focus", "diary", "calendar", "collection", "options", "quit"}
	case "break":
		focus = "snooze"
	}
	switch {
	case g.p.Plain:
		return []string{focus, "options", "quit"}
	case g.p.Dead:
		return []string{"new egg", "diary", "calendar", "collection", "options", "quit"}
	}
	nap := "sleep"
	if g.p.Asleep {
		nap = "wake"
	}
	return []string{focus, "feed", "play", "clean", "medicine", nap, "fetch", "diary", "calendar", "collection", "options", "quit"}
}

// choose runs a menu item and reports whether the app should quit.
func (g *game) choose(item string) bool {
	name, _, _ := strings.Cut(item, " ")
	switch name {
	case "quit":
		return true
	case "diary", "calendar", "collection", "options":
		g.panel = name
		return false
	case "rename":
		g.panel, g.typed = "name", g.p.Name
		return false
	case "update":
		g.panel = ""
		g.startUpdate()
		return false
	case "back":
		g.panel = "menu"
		return false
	case "sound":
		g.p.Mute = !g.p.Mute
	case "extras":
		g.p.NoSurprises = !g.p.NoSurprises
	case "moods":
		g.p.NoMoods = !g.p.NoMoods
	case "harsh":
		g.p.Harsh = !g.p.Harsh
	case "hat":
		g.p.NoHat = !g.p.NoHat
	case "plain":
		g.p.Plain = !g.p.Plain
		g.action, g.scene = "", ""
	default:
		g.act(item)
		g.panel = ""
	}
	g.save()
	return false
}

func (g *game) act(item string) {
	switch item {
	case "focus":
		g.focus.begin(time.Now())
		g.action, g.scene = "", ""
	case "stop focus":
		g.focus.stop()
	case "snooze":
		g.focus.snooze(time.Now())
	case "new egg":
		old := g.p
		g.p, g.logged = pet.New(old.Generation+1, old.Heir()), 0
		g.offer = ""
		g.p.Mute, g.p.NoMoods, g.p.Harsh, g.p.Plain, g.p.NoHat = old.Mute, old.NoMoods, old.Harsh, old.Plain, old.NoHat
		g.p.NoSurprises, g.p.Seen = old.NoSurprises, old.Seen
	default:
		do := item
		switch item {
		case "wake":
			do = "sleep"
		case "fetch":
			do = "play"
		}
		if !g.p.Do(do) {
			g.said, g.saidUntil = refusal(g.p, do), g.frame+180
			if g.p.Stage > 0 && !g.p.Asleep {
				g.perform("no", "no", 90)
			}
			g.beep(180)
			return
		}
		switch item {
		case "sleep", "wake":
			g.action, g.scene = "", ""
		case "feed":
			g.perform("eat", "feed", 240)
		case "play":
			g.perform("play", "play", 360)
		case "clean":
			g.perform("clean", "clean", 300)
		case "medicine":
			g.perform("medicine", "medicine", 210)
		case "fetch":
			g.startFetch()
		}
		g.happyUntil = g.frame + 90
		switch item {
		case "fetch":
			g.tune("play")
		default:
			g.tune(item)
		}
	}
}

// resize fits the window to what is shown, keeping the pet where it is.
func (g *game) resize() {
	if g.fetch != nil {
		return // the ball game owns the window
	}
	w, h := smallW, smallH
	switch {
	case g.panel != "":
		w, h = openW, openH
	case g.p.Plain:
		w, h = smallW, plainH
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
	g.p.Focusing = g.focus.phase == "focus" || g.p.Plain // a hidden pet waits too
	g.p.Advance(now.Sub(g.last).Seconds()*g.speed, false)
	g.last = now
	g.frame++
	select {
	case words := <-g.updated: // never ready while nil
		g.updated = nil
		g.say(words)
	default:
	}
	if g.frame > g.actionEnd {
		was := g.action
		g.action, g.scene = "", ""
		if was == "clean" {
			g.perform("shake", "shake", 90)
		}
	}
	if g.wasAsleep && !g.p.Asleep && !g.p.Dead && g.focus.phase != "focus" {
		g.perform("wake", "wake", 180)
	}
	if g.p.Asleep && g.action == "idle" { // dozed off mid-game
		g.action, g.scene = "", ""
	}
	g.wasAsleep = g.p.Asleep
	g.playAlone()

	if event, treat := g.focus.tick(now); event == "break" {
		g.p.Focusing = false
		if treat {
			g.p.Reward()
			g.perform("eat", "party", 360)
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

	if g.ghost && g.focus.phase == "" {
		g.focus.begin(now)
	}
	if g.fetch != nil {
		g.updateFetch()
		return nil
	}

	if g.panel == "name" {
		g.updateName()
		return nil
	}

	x, y := ebiten.CursorPosition()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		g.touched = g.frame
		if g.action == "idle" {
			g.action, g.scene = "", ""
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		if g.panel == "" {
			g.panel = "menu"
		} else {
			g.panel = ""
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		switch {
		case g.panel == "diary" || g.panel == "calendar" || g.panel == "collection":
			g.panel = ""
		case g.panel == "" && g.pop(x, y):
		case g.panel == "" && g.p.Plain:
			g.dragging, g.moved, g.grabX, g.grabY, g.fall = true, false, x, y, 0
		case y >= g.h-petW && !g.p.Plain:
			g.dragging, g.moved, g.grabX, g.grabY, g.fall = true, false, x, y, 0
		case g.panel == "menu" || g.panel == "options":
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
			switch {
			case g.moved:
			case g.p.Plain:
				if g.focus.phase == "" {
					g.focus.begin(now)
				} else {
					g.focus.stop()
				}
			case g.focus.phase != "focus" && g.p.Stage > 0 && !g.p.Dead: // a click is a pat
				g.pat()
			}
		}
	case g.panel == "" && !g.p.Plain && wy < ground: // dropped: fall to the floor
		g.fall++
		ebiten.SetWindowPosition(wx, min(ground, wy+g.fall))
		if wy+g.fall >= ground {
			g.landUntil = g.frame + 15
			if g.fall > 25 && g.p.Stage > 0 && !g.p.Dead && !g.p.Asleep && g.focus.phase != "focus" {
				g.perform("dizzy", "dizzy", 150)
				g.tune("dizzy")
			}
		}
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
	if g.panel != "" || p.Plain || g.focus.phase == "focus" || g.action != "" || p.Stage == 0 || p.Dead || p.Asleep || p.Sick {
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
	case p.NoMoods:
		if g.frame < g.happyUntil {
			return "happy"
		}
		return ""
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
	if action == "" && g.strolling() || g.fetch != nil && g.fetch.out {
		action = "walk"
	}
	if g.focus.phase == "focus" {
		tick = 20 // frozen: no blinking or breathing while you work
	}
	if g.skin != nil {
		name := mood
		switch action {
		case "eat", "play", "walk":
			name = action
		}
		return g.skin.frame(p.StageName(), name, tick)
	}
	gaze, scene := 0, ""
	switch {
	case g.dragging && g.moved:
		action, tick = "held", g.frame
	case g.frame < g.landUntil:
		action = "land"
	case g.focus.phase == "focus" || g.fetch != nil || p.Dead:
	case g.scene != "":
		scene, tick = g.scene, g.frame-g.sceneStart
	case p.Asleep:
		scene = g.ambient("sleep")
	case p.Stage == 0:
	case g.focus.phase == "break": // watch the mouse
		x, _ := ebiten.CursorPosition()
		gaze = watch(x, g.w)
	case action == "" && p.Sulking && !p.NoMoods:
		scene = g.ambient("cry")
	case action == "" && mood == "sad":
		scene = g.ambient("sad")
	case action == "" && g.panel == "" && mood != "sick":
		action, gaze = idle(g.frame)
	}
	return art.Draw(art.Look{Stage: p.StageName(), Form: p.Form, Mood: mood, Frame: tick,
		Dirty: !p.Dead && p.Clean < 40 && g.action != "clean", Action: action, Gaze: gaze, Hat: g.hat(time.Now()), Scene: scene})
}

// idle is the small move of the moment: every 8 seconds a yawn or a look
// around, then a rest.
func idle(frame int) (action string, gaze int) {
	t := frame % 480
	switch frame / 480 % 3 {
	case 1:
		if t < 70 {
			return "yawn", 0
		}
	case 2:
		if t < 50 {
			return "", -1
		}
		if t < 100 {
			return "", 1
		}
	}
	return "", 0
}

// watch turns the eyes towards a mouse at x, for a window w wide.
func watch(x, w int) int {
	switch {
	case x < w/2-petW/2:
		return -1
	case x > w/2+petW/2:
		return 1
	}
	return 0
}

func (g *game) Draw(screen *ebiten.Image) {
	if g.p.Plain && g.panel == "" {
		g.drawPlain(screen)
		return
	}
	if g.fetch != nil {
		g.drawFetch(screen)
		return
	}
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
	g.drawTargets(screen)

	switch g.panel {
	case "name":
		g.drawName(screen)
	case "menu", "options":
		g.drawMenu(screen)
	case "diary":
		g.drawDiary(screen)
	case "calendar":
		g.drawCalendar(screen)
	case "collection":
		g.drawCollection(screen)
	default:
		g.drawBubble(screen)
	}
}

func (g *game) Layout(int, int) (int, int) { return g.w, g.h }

// refusal says why the pet would not do something.
func refusal(p *pet.Pet, do string) string {
	switch {
	case p.Stage == 0:
		return "still an egg"
	case p.Asleep:
		return "zzz..."
	case do == "play":
		return "too tired"
	case do == "feed":
		return "too full"
	}
	return "no thanks"
}

// single stops a second Nibble from overwriting the same save.
func single(sock string) (net.Listener, error) {
	if c, err := net.Dial("unix", sock); err == nil {
		c.Close()
		return nil, errors.New("Nibble is already running")
	}
	os.Remove(sock) // left over from a crash
	return net.Listen("unix", sock)
}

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

// Run reads the flags and the save, then runs the pet until quit.
func Run() {
	fast := flag.Bool("fast", false, "whole life in 10 minutes (separate save)")
	focusMin := flag.Float64("focus", 25, "focus session, minutes")
	breakMin := flag.Float64("break", 5, "break, minutes")
	ghost := flag.Bool("clickthrough", false, "clicks pass through the pet; focus and breaks repeat on their own")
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
	lock, err := single(g.path + ".sock")
	if err != nil {
		log.Fatal(err)
	}
	defer lock.Close()
	if g.p, err = load(g.path); err != nil {
		log.Fatal(err)
	}
	if g.p.LastSeen > 0 {
		g.p.Advance(float64(time.Now().Unix()-g.p.LastSeen)*g.speed, true)
	}
	g.logged = len(g.p.Log)
	g.save()

	g.ghost = *ghost
	ebiten.SetWindowMousePassthrough(g.ghost)
	ebiten.SetWindowIcon([]image.Image{iconImage(128)})
	ebiten.SetWindowTitle("Nibble")
	ebiten.SetWindowSize(g.w, g.h)
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)
	ebiten.SetRunnableOnUnfocused(true)
	width, height := ebiten.Monitor().Size()
	ebiten.SetWindowPosition(width-openW-40, height-g.h-floor)
	if err := ebiten.RunGameWithOptions(g, &ebiten.RunGameOptions{X11ClassName: "Nibble", X11InstanceName: "nibble", ScreenTransparent: true, InitUnfocused: true}); err != nil {
		log.Fatal(err)
	}
	g.save()
}
