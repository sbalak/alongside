// Package age is the one place that decides a child's suggestion window.
package age

import "time"

// Window is the one-year range used to suggest topics.
// A child is in "3-4" from the third birthday until the fourth.
// ok is false before the third birthday and from the eighteenth birthday on.
func Window(dateOfBirth string, today time.Time) (label string, years int, ok bool) {
	dob, err := time.Parse("2006-01-02", dateOfBirth)
	if err != nil {
		return "", 0, false
	}
	years = completedYears(dob, dateOnly(today))
	if years < 3 || years >= 18 {
		return "", years, false
	}
	return itoa(years) + "-" + itoa(years+1), years, true
}

func dateOnly(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func completedYears(dob, today time.Time) int {
	years := today.Year() - dob.Year()
	if today.Month() < dob.Month() || (today.Month() == dob.Month() && today.Day() < dob.Day()) {
		years--
	}
	return years
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits [4]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}
