package search

import (
	"sort"
	"strings"
)

const (
	PageSize = 20
	MaxQuery = 120 // runes; the longest real name is far shorter
	// A current name should beat an equally good former one.
	oldNameWeight = 0.94
)

type Query struct {
	Text, State, Status string
	Page                int
}

type Result struct {
	Company
	Matched   string   `json:"matched,omitempty"` // why this row is here
	OnOldName bool     `json:"onOldName,omitempty"`
	Highlight []string `json:"highlight,omitempty"`
	SameName  int      `json:"sameName,omitempty"` // other companies with this name
	score     float64
}

type Facet struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

type Response struct {
	Results   []Result `json:"results"`
	Total     int      `json:"total"`
	Page      int      `json:"page"`
	Pages     int      `json:"pages"`
	States    []Facet  `json:"states"`
	Statuses  []Facet  `json:"statuses"`
	Elsewhere int      `json:"elsewhere"` // matches hidden by the filters
	Closest   []string `json:"closest"`   // names to try when nothing matches
	Notice    string   `json:"notice,omitempty"`
	Weak      bool     `json:"weak"` // no result is a confident match
}

// Search matches the text first and applies the filters afterwards, so it can
// say how many matches the filters are hiding.
func (ix *Index) Search(q Query) Response {
	res := Response{Results: []Result{}, Closest: []string{}}

	text := strings.TrimSpace(q.Text)
	if r := []rune(text); len(r) > MaxQuery {
		text = string(r[:MaxQuery])
		res.Notice = "That was very long, so only the first 120 characters were searched."
	}

	matches := ix.match(text, &res)

	states, statuses := map[string]int{}, map[string]int{}
	var kept []Result
	for _, m := range matches {
		stateOK := q.State == "" || m.State == q.State
		statusOK := q.Status == "" || m.Status == q.Status
		// Each dropdown counts what you would get by changing only that dropdown.
		if statusOK {
			states[m.State]++
		}
		if stateOK {
			statuses[m.Status]++
		}
		if stateOK && statusOK {
			kept = append(kept, m)
		}
	}
	res.States = ix.facets(states, func(r record) string { return r.State })
	res.Statuses = ix.facets(statuses, func(r record) string { return r.Status })

	res.Total = len(kept)
	if res.Total == 0 {
		res.Elsewhere = len(matches)
		if len(matches) == 0 && text != "" {
			res.Closest = ix.closest(text)
		}
	}
	res.Pages = max(1, (res.Total+PageSize-1)/PageSize)
	res.Page = min(max(q.Page, 1), res.Pages)
	if res.Total > 0 {
		start := (res.Page - 1) * PageSize
		res.Results = kept[start:min(start+PageSize, res.Total)]
		res.Weak = text != "" && kept[0].score < 0.75
	}
	return res
}

func (ix *Index) result(r record) Result {
	return Result{Company: r.Company, SameName: ix.twins[r.name.key()] - 1}
}

func (ix *Index) match(text string, res *Response) []Result {
	var out []Result
	if text == "" {
		for _, r := range ix.records {
			out = append(out, ix.result(r))
		}
		return out
	}

	if number, ok := asNumber(text); ok {
		for _, r := range ix.records {
			if score, why := numberScore(number, r.Number); score > 0 {
				m := ix.result(r)
				m.score, m.Matched = score, why
				out = append(out, m)
			}
		}
		// An exact number is one company; don't list look-alikes under it.
		for _, m := range out {
			if m.score == 1 {
				return []Result{m}
			}
		}
		rank(out)
		return out
	}

	typed, legal := meaningful(text)
	if len(typed) == 0 {
		res.Notice = "Words like “Private” and “Limited” are in most names. Type the distinctive part of the name."
		return nil
	}
	if len(typed) > 8 {
		typed = typed[:8]
	}

	for _, r := range ix.records {
		score, hits := nameScore(typed, r.name.words)
		onOld := false
		if r.OldName != "" {
			if s, h := nameScore(typed, r.old.words); s*oldNameWeight > score {
				score, hits, onOld = s*oldNameWeight, h, true
			}
		}
		if score == 0 {
			continue
		}
		// If the user typed a legal form, prefer companies of that form.
		if legal["private"] && !r.Public || !legal["private"] && legal["limited"] && r.Public {
			score += 0.01
		}
		m := ix.result(r)
		m.score, m.Highlight, m.OnOldName = score, hits, onOld
		switch {
		case onOld:
			m.Matched = "Matched on old name"
		case score < 0.85:
			m.Matched = "Close spelling"
		}
		out = append(out, m)
	}
	rank(out)
	return trim(out)
}

// rank keeps alphabetical order between equal scores.
func rank(m []Result) {
	sort.SliceStable(m, func(i, j int) bool { return m[i].score > m[j].score })
}

// trim drops the long tail of loose matches when there is a clearly good one.
func trim(m []Result) []Result {
	if len(m) == 0 {
		return m
	}
	floor := m[0].score - 0.22
	for i, r := range m {
		if r.score < floor {
			return m[:i]
		}
	}
	return m
}

// nameScore requires every typed word to match some word of the name. It also
// tries joining neighbours, so "blue peak" and "agroindia" both work.
func nameScore(typed, words []string) (float64, []string) {
	if len(words) == 0 {
		return 0, nil
	}
	used := make([]bool, len(words))
	var hits []string
	total, weight := 0.0, 0.0

	for i := 0; i < len(typed); i++ {
		best, at, span, eat := 0.0, -1, 1, 1
		for j, w := range words {
			if used[j] {
				continue
			}
			if s := wordScore(typed[i], w); s > best {
				best, at, span, eat = s, j, 1, 1
			}
			// one typed word covering two name words
			if j+1 < len(words) && !used[j+1] {
				if s := wordScore(typed[i], w+words[j+1]) * 0.95; s > best {
					best, at, span, eat = s, j, 2, 1
				}
			}
			// two typed words covering one name word
			if i+1 < len(typed) {
				if s := wordScore(typed[i]+typed[i+1], w) * 0.95; s > best {
					best, at, span, eat = s, j, 1, 2
				}
			}
		}
		if at < 0 {
			return 0, nil
		}
		for k := at; k < at+span; k++ {
			used[k] = true
			hits = append(hits, words[k])
		}
		w := float64(eat)
		total += best * w
		weight += w
		i += eat - 1
	}

	// Mostly "how much of what you typed matched", a little "how much of the
	// name you covered", so "Girnar Infra" ranks above "Girnar Infra India".
	covered := float64(len(hits)) / float64(len(words))
	return 0.88*total/weight + 0.12*covered, hits
}

// closest suggests names that match at least one typed word.
func (ix *Index) closest(text string) []string {
	typed, _ := meaningful(text)
	type hit struct {
		name  string
		score float64
	}
	var hits []hit
	for _, r := range ix.records {
		sum := 0.0
		for _, t := range typed[:min(len(typed), 8)] {
			best := 0.0
			for _, w := range r.name.words {
				s := wordScore(t, w)
				// Looser than real search: allow one extra typo.
				if s == 0 && len(t) >= 5 && distance([]rune(t), []rune(w)) <= allowedTypos(len(t))+1 {
					s = 0.4
				}
				best = max(best, s)
			}
			sum += best
		}
		if sum > 0 {
			hits = append(hits, hit{r.Name, sum})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })

	out, seen := []string{}, map[string]bool{}
	for _, h := range hits {
		if !seen[h.name] {
			seen[h.name] = true
			out = append(out, h.name)
		}
		if len(out) == 3 {
			break
		}
	}
	return out
}

// facets lists every value in the data, so dropdown options never disappear.
func (ix *Index) facets(counts map[string]int, field func(record) string) []Facet {
	seen := map[string]bool{}
	var out []Facet
	for _, r := range ix.records {
		if v := field(r); !seen[v] {
			seen[v] = true
			out = append(out, Facet{v, counts[v]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Value < out[j].Value })
	return out
}
