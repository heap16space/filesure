package search

import (
	"strings"
	"testing"
)

func index(t testing.TB) *Index {
	t.Helper()
	ix, err := New()
	if err != nil {
		t.Fatal(err)
	}
	return ix
}

func TestTopResult(t *testing.T) {
	ix := index(t)
	cases := []struct{ about, typed, wantName string }{
		{"exact", "Quillon Agro India Private Limited", "Quillon Agro India Private Limited"},
		{"missing letter", "chandka textiles", "Chandika Textiles Private Limited"},
		{"swapped letters", "bluepaek chemicals", "Bluepeak Chemicals Private Limited"},
		{"extra letter", "vasundhara packaging", "Vasundhra Packaging Limited"},
		{"two typos", "nilgiriqa healtcare", "Nilgirica Healthcare India Limited"},
		{"short legal form", "kaveriya trading pvt. ltd.", "Kaveriya Trading Private Limited"},
		{"split word", "blue peak chemicals", "Bluepeak Chemicals Private Limited"},
		{"joined words", "manthanlogistics", "Manthan Logistics Limited"},
		{"word order", "textiles chandika", "Chandika Textiles Private Limited"},
		{"old name", "everline foods", "Quillon Agro India Private Limited"},
		{"old name typo", "harborly electricals manthan", ""},
		{"number", "U63241UP2023PTC100000", "Chandika Textiles Private Limited"},
		{"number with spaces", "u63241 up 2023 ptc 100000", "Chandika Textiles Private Limited"},
		{"last six digits", "100411", "Quillon Agro India Private Limited"},
		{"number typo", "U63241UP2023PTC100009", "Chandika Textiles Private Limited"},
	}
	for _, c := range cases {
		got := ix.Search(Query{Text: c.typed})
		if c.wantName == "" {
			if got.Total != 0 {
				t.Errorf("%s: %q should match nothing, got %q", c.about, c.typed, got.Results[0].Name)
			}
			continue
		}
		if got.Total == 0 || got.Results[0].Name != c.wantName {
			t.Errorf("%s: %q: want %q first, got %+v", c.about, c.typed, c.wantName, got.Results)
		}
	}
}

func TestNearTwinsAreAllShownAndCounted(t *testing.T) {
	got := index(t).Search(Query{Text: "manthan logistics private limited"})
	states := map[string]bool{}
	for _, r := range got.Results {
		if r.Name == "Manthan Logistics Private Limited" {
			states[r.State] = true
			if r.SameName == 0 {
				t.Error("twin not flagged")
			}
		}
	}
	if len(states) < 4 {
		t.Errorf("want twins from several states, got %v", states)
	}
}

func TestFiltersSayWhatTheyHide(t *testing.T) {
	got := index(t).Search(Query{Text: "bluepeak chemicals", State: "Kerala"})
	if got.Total != 0 || got.Elsewhere == 0 {
		t.Errorf("want 0 shown and some elsewhere, got %d and %d", got.Total, got.Elsewhere)
	}
}

func TestOddInput(t *testing.T) {
	ix := index(t)
	if got := ix.Search(Query{}); got.Total != 600 || len(got.Results) != PageSize {
		t.Errorf("empty query should browse all, got %d", got.Total)
	}
	if got := ix.Search(Query{Text: "private limited"}); got.Total != 0 || got.Notice == "" {
		t.Error("legal words alone should explain themselves")
	}
	for _, in := range []string{"!!!", "zzzzqqqq", "कंपनी", "<script>", strings.Repeat("abc ", 5000)} {
		if got := ix.Search(Query{Text: in, Page: -3}); got.Total != 0 {
			t.Errorf("%.20q should match nothing, got %d", in, got.Total)
		}
	}
	if got := ix.Search(Query{Page: 9999}); got.Page != got.Pages {
		t.Error("page should be clamped")
	}
}

func BenchmarkSearch(b *testing.B) {
	ix := index(b)
	for i := 0; i < b.N; i++ {
		ix.Search(Query{Text: "nilgiriqa healtcare"})
	}
}
