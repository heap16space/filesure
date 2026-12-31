import { useEffect, useState } from 'react'

const blank = { q: '', state: '', status: '', page: 1 }

function fromURL() {
  const p = new URLSearchParams(location.search)
  return {
    q: p.get('q') ?? '',
    state: p.get('state') ?? '',
    status: p.get('status') ?? '',
    page: Number(p.get('page')) || 1,
  }
}

function toQueryString(params) {
  const p = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value && !(key === 'page' && value === 1)) p.set(key, value)
  }
  const s = p.toString()
  return s ? `?${s}` : ''
}

// The URL holds the search, so it can be shared, bookmarked and reloaded.
export function useSearch() {
  const [params, setParams] = useState(fromURL)
  const [state, setState] = useState({ data: null, loading: true, error: false })
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    const onBack = () => setParams(fromURL())
    addEventListener('popstate', onBack)
    return () => removeEventListener('popstate', onBack)
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    setState((s) => ({ ...s, loading: true, error: false }))
    // Wait for a short pause in typing before asking the server.
    const timer = setTimeout(async () => {
      history.replaceState(null, '', location.pathname + toQueryString(params))
      try {
        const res = await fetch('/api/search' + toQueryString(params), { signal: controller.signal })
        if (!res.ok) throw new Error(res.status)
        const data = await res.json()
        setState({ data, loading: false, error: false })
      } catch (err) {
        if (err.name !== 'AbortError') setState({ data: null, loading: false, error: true })
      }
    }, 180)
    return () => {
      clearTimeout(timer)
      controller.abort() // an older, slower answer must never replace a newer one
    }
  }, [params, attempt])

  // Any change other than paging goes back to page 1.
  const update = (change) => setParams((p) => ({ ...p, page: 1, ...change }))

  return {
    params,
    update,
    reset: () => setParams(blank),
    retry: () => setAttempt((n) => n + 1),
    ...state,
  }
}
