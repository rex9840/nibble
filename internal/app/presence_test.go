package app

import (
	"testing"
	"time"
)

func TestAStillPointerMeansNobodyIsThere(t *testing.T) {
	at := time.Unix(1_000_000, 0)
	var u presence
	see := func(wx, mx int, after time.Duration) bool {
		at = at.Add(after)
		u.see(wx, 0, mx, 500, at)
		return u.here(at)
	}
	if !see(0, 100, 0) {
		t.Fatal("someone started it")
	}
	if see(0, 100, awayAfter) {
		t.Fatal("still there with a still pointer")
	}
	if !see(0, 140, time.Second) {
		t.Fatal("the pointer moved")
	}
	see(0, 140, awayAfter)
	// the pet strolling shifts the readings; that is not the user
	if see(1, 141, time.Second) || see(2, 142, time.Second) || see(2, 143, time.Second) {
		t.Fatal("its own walk counted as the user")
	}
}
