package app

import "testing"

func TestHideAndSeek(t *testing.T) {
	const w = 1000
	s := &seek{spot: 2}
	if bushAt(bushX(2, w), 100, w, 120) != 2 || bushAt(0, 100, w, 120) != -1 {
		t.Fatal("bush hit areas")
	}
	s.ticks = 100
	if s.look(0) || s.look(1) || s.peek() != peekUp {
		t.Fatal("after two misses it should stay in sight")
	}
	for range finds {
		was := s.spot
		if !s.look(was) {
			t.Fatal("not found")
		}
		for range cheer {
			s.step()
		}
		if s.found < finds && s.spot == was {
			t.Fatal("hid in the same bush")
		}
	}
	if !s.won() || !s.over() {
		t.Fatal("three finds should win")
	}
}
