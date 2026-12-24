package app

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"nibble/internal/pet"
	"time"
)

func TestTimerCycleAndFreeSnooze(t *testing.T) {
	now := time.Unix(0, 0)
	tm := &timer{focusFor: 25 * time.Minute, restFor: 5 * time.Minute, snoozeFor: 5 * time.Minute}
	tm.begin(now)
	if e, _ := tm.tick(now.Add(24 * time.Minute)); e != "" {
		t.Fatal("early")
	}
	e, treat := tm.tick(now.Add(25 * time.Minute))
	if e != "break" || !treat {
		t.Fatal("no break", e, treat)
	}
	tm.snooze(now.Add(25 * time.Minute))
	e, treat = tm.tick(now.Add(31 * time.Minute))
	if e != "break" || treat {
		t.Fatal("snooze must chime again without a second treat", e, treat)
	}
	tm.tick(now.Add(time.Hour))
	if tm.phase != "" {
		t.Fatal("break should end")
	}
}

func TestSkin(t *testing.T) {
	dir := t.TempDir()
	write := func(name, s string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.Create(filepath.Join(dir, "sheet.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 32, 16))); err != nil {
		t.Fatal(err)
	}
	f.Close()
	write("skin.json", `{"size":16,"animations":{"idle":[0],"walk":[0,1]}}`)
	s, err := loadSkin(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.frame("adult", "eat", 99).Bounds().Dx(); got != 16 {
		t.Fatal("fallback to idle failed", got)
	}
	write("skin.json", `{"size":16,"animations":{"idle":[2]}}`)
	if _, err := loadSkin(dir); err == nil {
		t.Fatal("out-of-range frame accepted")
	}
}

func TestExampleSkin(t *testing.T) {
	if _, err := loadSkin("../../skins/example"); err != nil {
		t.Fatal(err)
	}
}

func TestFetch(t *testing.T) {
	f := &fetch{pet: 100}
	for n := 1; n <= catches; n++ {
		f.throw(float64(100+400*(n%2)), 0)
		for i := 0; i < 2000 && f.out; i++ {
			f.step()
		}
		if f.caught != n {
			t.Fatalf("throw %d not caught: pet=%.0f ball=%.0f", n, f.pet, f.ball)
		}
	}
	if !f.over() {
		t.Fatal("game should end")
	}
}

func TestSingleInstance(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "s")
	l, err := single(sock)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		if c, err := l.Accept(); err == nil {
			c.Close()
		}
	}()
	if _, err := single(sock); err == nil {
		t.Fatal("second instance allowed")
	}
}

func TestHardThrowGoesRound(t *testing.T) {
	const w = 1280
	f := &fetch{pet: 640}
	f.throw(900, w)
	for i := 0; i < 2000 && f.out; i++ {
		f.step()
	}
	if f.caught != 1 || f.pet < w {
		t.Fatalf("pet should cross the edge and catch: pet=%.0f ball=%.0f", f.pet, f.ball)
	}
	if x := around(-10, w); x != w-10 {
		t.Fatalf("around(-10) = %v", x)
	}
}

func TestRefusalSaysWhy(t *testing.T) {
	p := &pet.Pet{Stage: 1, Energy: 8}
	if p.Do("play") || refusal(p, "play") != "too tired" {
		t.Fatal("a tired pet should say so")
	}
}

func TestIdleWatchAndHats(t *testing.T) {
	if a, _ := idle(480); a != "yawn" {
		t.Fatal("no yawn")
	}
	if _, g := idle(960); g != -1 {
		t.Fatal("no look around")
	}
	if watch(0, 112) != -1 || watch(56, 112) != 0 || watch(500, 112) != 1 {
		t.Fatal("watch")
	}
	p := &pet.Pet{Sessions: 5}
	if p.Hat() != "cap" {
		t.Fatal(p.Hat())
	}
	p.NoHat = true
	if p.Hat() != "" {
		t.Fatal("hat off")
	}
}

func TestGraceAfterBreak(t *testing.T) {
	now := time.Now()
	tm := timer{focusFor: time.Minute, restFor: time.Minute}
	tm.begin(now)
	tm.tick(now.Add(time.Minute))
	end := now.Add(2 * time.Minute)
	tm.tick(end)
	if tm.phase != "" || !tm.calm.Equal(end.Add(grace)) {
		t.Fatal("no quiet time after the break", tm.phase, tm.calm)
	}
}
