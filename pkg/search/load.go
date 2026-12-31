// Package search finds companies by name, old name or company number,
// even when the input is misspelt. Everything is held in memory.
package search

import (
	"bytes"
	_ "embed"
	"encoding/csv"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

//go:embed companies.csv
var csvFile []byte

// Company is one row of the list, as sent to the browser.
type Company struct {
	Number       string `json:"number"`
	Name         string `json:"name"`
	OldName      string `json:"oldName,omitempty"`
	State        string `json:"state"`
	Incorporated string `json:"incorporated"`
	Status       string `json:"status"`
	Capital      int64  `json:"capital"`
	Public       bool   `json:"public"`
}

type record struct {
	Company
	name, old indexedName
}

// Index is read-only after New, so it is safe to share between requests.
type Index struct {
	records []record
	twins   map[string]int // how many companies share a current name
}

// New loads the built-in company list.
func New() (*Index, error) {
	rows, err := csv.NewReader(bytes.NewReader(csvFile)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read companies.csv: %w", err)
	}
	want := "company_number,name,old_name,state,incorporated,status,paid_up_capital_inr"
	if len(rows) < 2 || strings.Join(rows[0], ",") != want {
		return nil, fmt.Errorf("companies.csv: expected header %q", want)
	}

	ix := &Index{twins: map[string]int{}}
	for i, r := range rows[1:] {
		capital, err := strconv.ParseInt(r[6], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("companies.csv line %d: bad capital %q", i+2, r[6])
		}
		rec := record{
			Company: Company{
				Number: r[0], Name: r[1], OldName: r[2], State: r[3],
				Incorporated: r[4], Status: r[5], Capital: capital,
				Public: strings.Contains(r[0], "PLC"),
			},
			name: indexName(r[1]),
			old:  indexName(r[2]),
		}
		ix.records = append(ix.records, rec)
		ix.twins[rec.name.key()]++
	}
	// Alphabetical order is the default for browsing and the last tie-break.
	sort.SliceStable(ix.records, func(i, j int) bool {
		a, b := ix.records[i], ix.records[j]
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.State < b.State
	})
	return ix, nil
}
