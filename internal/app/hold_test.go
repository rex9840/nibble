package app

import (
	"testing"
	"time"
)

func TestPressAndHoldOpensTheMenu(t *testing.T) {
	held := func(ticks int, moved bool) *game {
		g := &game{dragging: true, moved: moved, touched: 100, frame: 100 + ticks}
		g.holdMenu()
		return g
	}
	if g := held(holdFor, false); g.panel != "menu" || g.dragging {
		t.Fatal("no menu, or the release would still pat:", g.panel, g.dragging)
	}
	if g := held(holdFor-1, false); g.panel != "" || !g.dragging {
		t.Fatal("a short click must still pat")
	}
	if g := held(holdFor, true); g.panel != "" || !g.dragging {
		t.Fatal("a drag must still drag")
	}
}

func TestASleptComputerCountsAsAway(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	if away(now.Add(-time.Second/60), now) || !away(now.Add(-48*time.Hour), now) {
		t.Fatal("a long gap between ticks means nobody could look after it")
	}
}

func TestAShakyHandIsStillAPress(t *testing.T) {
	if dragged(8, -8) || !dragged(0, 11) || !dragged(-11, 0) {
		t.Fatal("wrong line between a press and a drag")
	}
	if holdFor < 60 {
		t.Fatal("a slow click would open the menu")
	}
}
