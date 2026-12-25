package pet

// The pet's own calendar: one of our hours is one of its days, so a whole life
// is six months of four weeks.
const (
	DayLength = 3600.0 // life-seconds
	MonthDays = 28
)

var Months = []string{"Sprout", "Bloom", "Sunny", "Harvest", "Frost", "Starry"}

// Specials are the days of each month worth celebrating.
var Specials = map[int]string{
	1: "birthday", 4: "balloon day", 7: "splash day", 10: "picnic", 13: "rainbow day",
	16: "snow day", 19: "star night", 22: "friend visit", 25: "gift day", 28: "fireworks",
}

// Date is the month's name and the day in it, from 1, at a given age.
func Date(age float64) (month string, day int) {
	n := int(age / DayLength)
	return Months[n/MonthDays%len(Months)], n%MonthDays + 1
}

// LastSpecial is the most recent special day at a given age, today included,
// and its number counted from the first day.
func LastSpecial(age float64) (name string, n int) {
	for n = int(age / DayLength); n > 0 && Specials[n%MonthDays+1] == ""; n-- {
	}
	return Specials[n%MonthDays+1], n
}

// NextSpecial is the special day coming up, or today's, and how many days away.
func NextSpecial(day int) (name string, in int) {
	for ; in < MonthDays; in++ {
		if name = Specials[(day-1+in)%MonthDays+1]; name != "" {
			break
		}
	}
	return name, in
}
