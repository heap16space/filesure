import { useEffect, useRef } from 'react'
import CompanyRow from './components/CompanyRow.jsx'
import Empty from './components/Empty.jsx'
import { useSearch } from './useSearch.js'

const MAX = 120

const examples = [
  ['A spelling mistake', 'vasundhara packging'],
  ['An old name', 'Everline Foods'],
  ['Last 6 digits of a number', '100411'],
]

function Select({ label, all, value, options, onChange }) {
  return (
    <label className="select">
      <span>{label}</span>
      <select value={value} onChange={(e) => onChange(e.target.value)}>
        <option value="">{all}</option>
        {options.map((o) => (
          <option key={o.value} value={o.value}>{`${o.value} (${o.count})`}</option>
        ))}
        {/* keeps a value from a shared link visible while loading */}
        {value && !options.some((o) => o.value === value) && <option value={value}>{value}</option>}
      </select>
    </label>
  )
}

export default function App() {
  const { params, update, reset, retry, data, loading, error } = useSearch()
  const input = useRef(null)
  const { q, state, status, page } = params

  // "/" jumps to the search box.
  useEffect(() => {
    const onKey = (e) => {
      if (e.key === '/' && !['INPUT', 'SELECT'].includes(document.activeElement.tagName)) {
        e.preventDefault()
        input.current.focus()
      }
    }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  }, [])

  const goToPage = (n) => {
    update({ page: n })
    scrollTo({ top: 0 })
  }

  const count = data && (data.total === 1 ? '1 company' : `${data.total} companies`)

  return (
    <main>
      <header>
        <p className="kicker">A register of 600 companies</p>
        <h1>Company <em>search</em></h1>
        <p>Search by name, old name or company number. Spelling does not have to be exact.</p>
      </header>

      <form role="search" onSubmit={(e) => { e.preventDefault(); input.current.blur() }}>
        <div className="box">
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <circle cx="10.5" cy="10.5" r="6.5" />
            <path d="m15.5 15.5 5 5" />
          </svg>
          <input
            ref={input}
            type="text"
            inputMode="search"
            enterKeyHint="search"
            value={q}
            maxLength={MAX}
            autoFocus={matchMedia('(pointer: fine)').matches}
            autoComplete="off"
            spellCheck="false"
            aria-label="Company name, old name or number"
            placeholder="Name or company number"
            onChange={(e) => update({ q: e.target.value })}
          />
          {q && (
            <button type="button" onClick={() => { update({ q: '' }); input.current.focus() }}>Clear</button>
          )}
          {!q && <kbd title="Press / to search">/</kbd>}
        </div>
        {q.length >= MAX && <p className="hint">The search box holds {MAX} characters. Part of the name is enough.</p>}

        <div className="filters">
          <Select label="State" all="All states" value={state} options={data?.states ?? []} onChange={(v) => update({ state: v })} />
          <Select label="Status" all="Any status" value={status} options={data?.statuses ?? []} onChange={(v) => update({ status: v })} />
          {(state || status) && (
            <button type="button" className="link" onClick={() => update({ state: '', status: '' })}>Remove filters</button>
          )}
        </div>
      </form>

      {!q && !state && !status && page === 1 && (
        <p className="examples">
          <span>Try</span>
          {examples.map(([label, value]) => (
            <button type="button" key={value} onClick={() => update({ q: value })}>
              <strong>{value}</strong> <small>{label.toLowerCase()}</small>
            </button>
          ))}
        </p>
      )}

      <p className="count" role="status">
        {error ? '' : loading ? 'Searching…' : data.total > 0 && (q.trim() ? `${count} found` : `${count}, A to Z`)}
      </p>

      {error && (
        <div className="empty">
          <h2>Search did not load</h2>
          <p>Check your connection and try again.</p>
          <button type="button" className="primary" onClick={retry}>Try again</button>
          <button type="button" onClick={reset}>Start over</button>
        </div>
      )}

      {data && !error && (
        <section className={loading ? 'stale' : ''} aria-busy={loading}>
          {data.notice && <p className="notice">{data.notice}</p>}
          {data.weak && <p className="notice">No close match. These are the nearest ones.</p>}

          {data.total > 0 ? (
            <ul className="results">
              {data.results.map((c, i) => <CompanyRow key={c.number} company={c} index={i} />)}
            </ul>
          ) : (
            !data.notice?.startsWith('Words like') && <Empty data={data} params={params} update={update} />
          )}

          {data.pages > 1 && (
            <nav aria-label="Pages">
              <button type="button" disabled={data.page <= 1} onClick={() => goToPage(data.page - 1)}>Previous</button>
              <span>Page {data.page} of {data.pages}</span>
              <button type="button" disabled={data.page >= data.pages} onClick={() => goToPage(data.page + 1)}>Next</button>
            </nav>
          )}
        </section>
      )}

      <footer>All companies shown here are made up.</footer>
    </main>
  )
}
