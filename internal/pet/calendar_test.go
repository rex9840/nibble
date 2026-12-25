package pet

import (
	"fmt"
	"testing"
)

func TestCalendar(t *testing.T) {
	for age, want := range map[float64]string{0: "Sprout 1", 27 * DayLength: "Sprout 28", 28 * DayLength: "Bloom 1", Lifespan - 1: "Starry 28"} {
		m, d := Date(age)
		if got := fmt.Sprintf("%s %d", m, d); got != want {
			t.Errorf("age %v: %s, want %s", age, got, want)
		}
	}
	if name, n := LastSpecial(30 * DayLength); name != "birthday" || n != 28 {
		t.Error(name, n)
	}
	if name, in := NextSpecial(26); name != "fireworks" || in != 2 {
		t.Error(name, in)
	}
}
