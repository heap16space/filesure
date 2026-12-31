package search

import (
	"strings"
	"unicode"
)

// asNumber reports whether the input looks like (part of) a company number.
// Spaces and dashes are ignored: "U63241 UP 2023" is fine.
func asNumber(q string) (string, bool) {
	var b strings.Builder
	digits := 0
	for _, r := range strings.ToUpper(q) {
		switch {
		case unicode.IsDigit(r):
			digits++
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '.' || r == '/':
		default:
			return "", false
		}
	}
	s := b.String()
	// Company numbers are mostly digits; names are not.
	return s, digits >= 4 && digits*2 >= len(s)
}

// confusable fixes the letter-for-digit slips people make when retyping.
var confusable = strings.NewReplacer("O", "0", "I", "1")

func numberScore(typed, number string) (float64, string) {
	switch {
	case typed == number:
		return 1, "Company number"
	case strings.HasPrefix(number, typed):
		return 0.95, "Company number starts with this"
	case strings.Contains(number, typed):
		return 0.9, "Part of the company number"
	case confusable.Replace(typed) == confusable.Replace(number):
		return 0.88, "Company number, O/0 or I/1 mixed up"
	}
	// A full number typed with one or two mistakes.
	if len(typed) >= 18 {
		if d := distance([]rune(typed), []rune(number)); d <= 2 {
			return 0.8 - 0.1*float64(d), "Company number, close match"
		}
	}
	return 0, ""
}
