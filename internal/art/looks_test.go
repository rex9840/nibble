package art

import "testing"

func TestHornsStayUnderAHat(t *testing.T) {
	bare, capped := Draw(Look{Stage: "adult", Frame: 20}), Draw(Look{Stage: "adult", Frame: 20, Hat: "cap"})
	found := 0
	for y := range Size / 3 {
		for x := range Size {
			if bare.RGBAAt(x, y) == dot[""] {
				found++
				if capped.RGBAAt(x, y) != dot[""] && (x < 10 || x > 21) {
					t.Error("hat hides a horn at", x, y)
				}
			}
		}
	}
	if found == 0 {
		t.Fatal("no horns")
	}
}

func TestEveryColourAndPatternIsItsOwn(t *testing.T) {
	seen := map[string]string{}
	for _, c := range []string{"", "courage", "mood", "patience", "trust"} {
		for _, p := range []string{"", "courage", "mood", "patience", "trust"} {
			pix := string(Draw(Look{Stage: "adult", Color: c, Pattern: p, Frame: 20}).Pix)
			if other, ok := seen[pix]; ok {
				t.Errorf("%q/%q looks like %s", c, p, other)
			}
			seen[pix] = c + "/" + p
		}
	}
}
