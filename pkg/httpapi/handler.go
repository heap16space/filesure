// Package httpapi turns HTTP requests into searches.
package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"

	"companysearch/pkg/search"
)

var load = sync.OnceValues(search.New) // the CSV is parsed once per process

// Search handles GET /api/search?q=&state=&status=&page=
func Search(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ix, err := load()
	if err != nil {
		log.Print(err)
		http.Error(w, "company list unavailable", http.StatusInternalServerError)
		return
	}
	p := r.URL.Query()
	page, _ := strconv.Atoi(p.Get("page")) // bad input becomes page 1

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, s-maxage=3600")
	err = json.NewEncoder(w).Encode(ix.Search(search.Query{
		Text: p.Get("q"), State: p.Get("state"), Status: p.Get("status"), Page: page,
	}))
	if err != nil {
		log.Print(err)
	}
}
