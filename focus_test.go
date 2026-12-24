package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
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
	if _, err := loadSkin("skins/example"); err != nil {
		t.Fatal(err)
	}
}

func TestFetch(t *testing.T) {
	f := &fetch{pet: 100}
	for n := 1; n <= catches; n++ {
		f.throw(float64(100 + 400*(n%2)))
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
