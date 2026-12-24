package main

import "time"

// grace is the quiet time after a break, before the pet asks for things again.
const grace = 5 * time.Minute

// timer is the focus/break cycle. Phases: "" (idle), focus, break.
type timer struct {
	phase                        string
	start, end                   time.Time
	focusFor, restFor, snoozeFor time.Duration
	rewarded                     bool
	calm                         time.Time // no reminders until then
}

func (t *timer) begin(now time.Time) {
	t.phase, t.start, t.end, t.rewarded = "focus", now, now.Add(t.focusFor), false
}

func (t *timer) stop() { t.phase = "" }

// snooze goes quiet again for a while, with no penalty.
func (t *timer) snooze(now time.Time) {
	t.phase, t.start, t.end = "focus", now, now.Add(t.snoozeFor)
}

// tick returns "break" when a focus stretch ends, with treat set the first time per session.
func (t *timer) tick(now time.Time) (event string, treat bool) {
	if t.phase == "" || now.Before(t.end) {
		return "", false
	}
	if t.phase == "break" {
		t.phase, t.calm = "", now.Add(grace)
		return "", false
	}
	treat, t.rewarded = !t.rewarded, true
	t.phase, t.start, t.end = "break", now, now.Add(t.restFor)
	return "break", treat
}
