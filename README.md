# Company search

Fuzzy search over 600 made-up companies: by current name, old name or company
number, with typos. Go backend, React frontend, no database.

**Live:** _add your link here_

## Run

Needs Go 1.22+ and Node 22.

```sh
cd web && npm ci && npm run build && cd ..
go run ./cmd/server        # http://localhost:8080  (PORT overrides)
go test ./...
go test -run x -bench . ./pkg/search
```

For frontend work, keep the Go server running and use `npm run dev` in `web/`.

## Architecture

```mermaid
flowchart LR
    UI["React page"] -->|"GET /api/search"| H["pkg/httpapi"]
    H --> S["pkg/search"]
    CSV[("companies.csv<br/>embedded in binary")] -->|"parsed once per process"| S
    S -->|"JSON"| UI
```

The same handler has two entry points: `api/search.go` (Vercel function) and
`cmd/server` (ordinary HTTP server, which also serves `web/dist`).

The CSV is compiled in with `go:embed`. The index is read-only after loading, so
concurrent requests need no locks. A data change means a redeploy.

## Request lifecycle

```mermaid
flowchart TD
    Q["q, state, status, page"] --> C["Trim, cap at 120 characters"]
    C --> E{"Empty?"}
    E -->|yes| ALL["All companies, A to Z"]
    E -->|no| N{"4+ digits, and at least<br/>half the input?"}
    N -->|yes| NUM["Match company number"]
    N -->|no| T["Lower-case, strip punctuation,<br/>set aside Private / Limited"]
    T --> M["Score against current and old names"]
    M --> R["Sort, drop weak tail"]
    ALL --> F["Apply state and status filters"]
    NUM --> F
    R --> F
    F --> P["Facet counts and paging (20 per page)"]
    P --> Z{"Any results?"}
    Z -->|yes| OUT["Return results"]
    Z -->|no| HELP["Return hidden-by-filter count<br/>or closest names"]
```

## API

`GET /api/search?q=vasundhara+packging&state=Maharashtra&status=Active&page=1`

All parameters are optional. A bad `page` is clamped.

| Field | Meaning |
|---|---|
| `results` | Up to 20 companies, each with why it matched and words to highlight |
| `total`, `page`, `pages` | Paging |
| `states`, `statuses` | Dropdown options with counts |
| `elsewhere` | Matches hidden by the filters, when nothing is shown |
| `closest` | Up to 3 names to try, when nothing matches at all |
| `weak` | The best match is not a confident one |
| `notice` | Message about the input, such as "too long" |

Only `GET` is allowed (405 otherwise).

## Matching

Each typed word is scored against each word of a name:

| Match | Score |
|---|---|
| Exact | 1.0 |
| Prefix (still typing) | 0.75 to 0.95 |
| 1 typo | 0.82 |
| 2 typos | 0.68 |
| Misspelt prefix (5+ letters, 1 typo) | 0.60 |

- Typos are Damerau-Levenshtein distance: insert, delete, replace, swap.
- Allowed typos: none up to 3 letters, 1 for 4 to 6, 2 for 7 or more.
- Every typed word must match. Only the first 8 words are used.
- Split and joined words (`blue peak`, `manthanlogistics`) are tried too.
- Name score = `0.88 × typed words matched + 0.12 × share of the name covered`.
- Old-name scores are multiplied by 0.94, so a current name wins a near tie.
- Results more than 0.22 below the best one are dropped.

Company numbers, best first: exact, prefix, substring (e.g. last 6 digits),
O/0 or I/1 mix-up, then up to 2 typos if 18+ characters were typed. An exact
number returns only that company.

## Decisions and trade-offs

| Choice | Why | Cost |
|---|---|---|
| In-memory, no MongoDB | 600 rows; a search takes about 2 ms; Mongo alone does not do this typo matching | Linear scan, does not scale to millions |
| Own matcher, no library | Rules specific to company names, each one testable | Weights tuned by hand |
| Server-side search | Browser never downloads the whole list | A network call per search (debounced 180 ms, stale ones cancelled) |
| Filters applied after matching | Can say how many matches are hidden, and give live counts | Filters do not narrow the scan |

**At real scale** (millions of companies) the matcher would be replaced by a
search engine (OpenSearch, Typesense or MongoDB Atlas Search) behind the same API.

## Layout

```
api/search.go      Vercel entry point
cmd/server/        local or self-hosted server
pkg/httpapi/       query string in, JSON out
pkg/search/        load.go, text.go, number.go, search.go, tests, CSV
web/src/           React page
ai-chats/          exported AI conversations
```

## Deploy (Vercel)

Push to a public GitHub repo, import it on vercel.com and press Deploy.
`vercel.json` holds the build settings.

## Known limits

- A state typed into the search box is not understood; use the filter.
- Matches spelling, not sound.
- English letters only.
- No rate limiting.

