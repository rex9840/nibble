package app

import "testing"

func TestHideAndSeek(t *testing.T) {
	s := &seek{x: 12, y: -7}
	x, y, there := 0, 0, false
	for range 10 {
		if x, y, there = s.move(x, y); there {
			break
		}
	}
	if !there || x != 12 || y != -7 {
		t.Fatal("never arrived:", x, y)
	}
	for range 50 {
		x, y := spot(0, 0, 1800, 900)
		if x < 0 || x >= 1800 || y < 0 || y >= 900 {
			t.Fatal("off screen:", x, y)
		}
	}
	s.find()
	if s.found != 0 {
		t.Fatal("found while running")
	}
	s.to(hidden)
	s.find()
	s.find()
	if s.found != 1 || s.phase != found {
		t.Fatal("one find per hiding place")
	}
}
