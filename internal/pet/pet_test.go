package pet

import "testing"

// care plays a whole life, tending every "every" life-hours.
func care(every int) *Pet {
	p := New(1, "")
	for h := 0; !p.Dead && h < 24*8; h++ {
		p.Advance(3600, false)
		if every > 0 && h%every == 0 {
			if p.Asleep {
				p.Do("sleep")
			}
			for _, a := range []string{"feed", "play", "clean", "medicine"} {
				p.Do(a)
			}
		}
	}
	return p
}

func TestLives(t *testing.T) {
	good := care(2)
	if colour, _ := good.Looks(); !good.Dead || colour == "" || good.Age < Lifespan {
		t.Fatalf("good care: dead=%v colour=%q age=%v care=%v", good.Dead, colour, good.Age, good.Care())
	}
	neglected := care(0)
	if !neglected.Dead || neglected.Age >= Lifespan {
		t.Fatalf("neglect should end early: age=%v", neglected.Age)
	}
}

func TestGentleAndFocus(t *testing.T) {
	p := New(1, "")
	p.Gentle = true
	p.Advance(Lifespan/2, false)
	if p.Dead || p.Health < 10 {
		t.Fatalf("gentle neglect killed: dead=%v health=%v", p.Dead, p.Health)
	}
	p = New(1, "")
	p.Advance(3600, false)
	food := p.Food
	p.Focusing = true
	p.Advance(3600, false)
	if p.Food != food {
		t.Fatal("needs drained during focus")
	}
	p.Reward()
	if p.Sessions != 1 || p.Food <= food {
		t.Fatalf("no treat: %d %v", p.Sessions, p.Food)
	}
}

func TestTwoDaysUncaredForKills(t *testing.T) {
	const day = 24 * 3600
	for _, away := range []bool{true, false} {
		p := New(1, "")
		p.Advance(day+3600, away)
		if p.Dead || p.Health != 10 {
			t.Fatal("after a day:", p.Dead, p.Health)
		}
		p.Advance(day, away)
		if !p.Dead {
			t.Fatal("after two days still alive")
		}
	}
	p := New(1, "")
	p.Advance(day+3600, true)
	p.Do("feed")
	p.Advance(day, true)
	if p.Dead {
		t.Fatal("care should start the two days again")
	}
	p = New(1, "")
	p.Gentle = true
	p.Advance(Lifespan*3, true)
	if p.Dead || p.Health < 10 || p.Age >= Lifespan {
		t.Fatalf("gentle: dead=%v health=%v age=%v", p.Dead, p.Health, p.Age)
	}
}

func TestOldSaveGetsAFreshStart(t *testing.T) {
	p := New(1, "")
	p.Counting = false // as loaded from an older save
	p.Advance(10*24*3600, true)
	if p.Dead || p.Neglect != 0 {
		t.Fatal("an older pet died on updating:", p.Dead, p.Neglect)
	}
}

func TestEggIgnoresActions(t *testing.T) {
	if New(1, "").Do("feed") {
		t.Fatal("egg ate")
	}
}

func TestName(t *testing.T) {
	p := New(0, "")
	if p.Called() != "Nibble" {
		t.Fatal(p.Called())
	}
	p.Name = "Momo\n\u00e9 the very long"
	if got := p.Called(); got != "Momo the v" {
		t.Fatalf("%q", got)
	}
}
