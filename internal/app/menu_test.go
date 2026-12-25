package app

import (
	"testing"

	"nibble/internal/pet"
)

func TestMenuFitsItsPanel(t *testing.T) {
	for _, panel := range []string{"menu", "options"} {
		g := &game{p: pet.New(1, ""), panel: panel}
		for _, stage := range []int{0, 1} {
			g.p.Stage = stage
			if last := button(len(g.items()) - 1); last.Max.Y > menuTop+menuH-2 {
				t.Error(panel, "overflows:", g.items())
			}
		}
	}
}
