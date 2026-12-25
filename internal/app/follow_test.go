package app

import "testing"

func TestBesideThePointer(t *testing.T) {
	for _, m := range [][2]int{{500, 400}, {1919, 0}, {0, 1079}} {
		x, y, there := 900, 900, false
		for range 1000 {
			if x, y, there = beside(x, y, m[0], m[1], 112, 120, 1920, 1080); there {
				break
			}
		}
		over := m[0] >= x && m[0] < x+112 && m[1] >= y && m[1] < y+120
		if nx, ny, _ := beside(x, y, x+56, y+60, 112, 120, 1920, 1080); nx != x || ny != y {
			t.Fatal("it ran from a pointer on it")
		}
		if !there || over || x < 0 || y < 0 || x > 1920-112 || y > 1080-120 {
			t.Fatal(m, x, y, there)
		}
	}
}
