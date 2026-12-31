package search

import (
	"strings"
	"unicode"
)

// Legal-form words appear in almost every name, so they never decide a match.
var legalWords = map[string]string{
	"private": "private", "pvt": "private", "pte": "private", "pv": "private",
	"limited": "limited", "ltd": "limited", "limted": "limited", "limitd": "limited",
	"privat": "private", "pirvate": "private",
}

type indexedName struct {
	words []string // meaningful words, lower case
}

func (n indexedName) key() string { return strings.Join(n.words, " ") }

// split lower-cases s and breaks it on anything that is not a letter or digit,
// so "Infra (India) Pvt. Ltd." and "infra india pvt ltd" look the same.
func split(s string) []string {
	s = strings.ReplaceAll(strings.ToLower(s), "&", " and ")
	return strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// meaningful separates legal-form words from the words that identify a company.
func meaningful(s string) (words []string, legal map[string]bool) {
	legal = map[string]bool{}
	for _, w := range split(s) {
		if form, ok := legalWords[w]; ok {
			legal[form] = true
			continue
		}
		words = append(words, w)
	}
	return words, legal
}

func indexName(s string) indexedName {
	words, _ := meaningful(s)
	return indexedName{words: words}
}

// distance is the Damerau-Levenshtein edit distance: insert, delete, replace
// or swap two neighbouring letters each cost 1.
func distance(a, b []rune) int {
	prev2 := make([]int, len(b)+1)
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				cur[j] = min(cur[j], prev2[j-2]+1)
			}
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return prev[len(b)]
}

// allowedTypos grows with word length: short words must be exact.
func allowedTypos(n int) int {
	switch {
	case n <= 3:
		return 0
	case n <= 6:
		return 1
	default:
		return 2
	}
}

// wordScore rates how well a typed word matches a word in a name, 0 to 1.
func wordScore(typed, word string) float64 {
	if typed == word {
		return 1
	}
	t, w := []rune(typed), []rune(word)
	if strings.HasPrefix(word, typed) { // still typing
		return 0.75 + 0.2*float64(len(t))/float64(len(w))
	}
	limit := allowedTypos(len(t))
	if limit == 0 {
		return 0
	}
	if d := distance(t, w); d <= limit {
		return 0.82 - 0.14*float64(d-1)
	}
	// A misspelt beginning of a longer word, e.g. "sahyadr" for "sahyadriya".
	if len(t) >= 5 && len(w) > len(t) && distance(t, w[:len(t)]) == 1 {
		return 0.6
	}
	return 0
}
