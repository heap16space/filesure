import { useState } from 'react'
import { capital, date } from '../format.js'

// Bold the words that matched, so the reason for a result is visible.
function Marked({ text, words }) {
  if (!words?.length) return text
  return text.split(/([A-Za-z0-9]+)/).map((part, i) =>
    words.includes(part.toLowerCase()) ? <mark key={i}>{part}</mark> : part,
  )
}

// A company number is five facts run together; spacing them makes twins easy
// to compare. The gaps are only visual, so selecting it still copies cleanly.
function Segments({ number }) {
  const parts = number.match(/^([A-Z])(\d{5})([A-Z]{2})(\d{4})([A-Z]{3})(\d{6})$/)
  if (!parts) return number
  return parts.slice(1).map((part, i) => <span key={i}>{part}</span>)
}

function CopyNumber({ number }) {
  const [copied, setCopied] = useState(false)
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(number)
      setCopied(true)
      setTimeout(() => setCopied(false), 1500)
    } catch {
      // Clipboard blocked: the number is still on screen to select.
    }
  }
  return (
    <p className="number">
      <code><Segments number={number} /></code>
      <button type="button" className={copied ? 'copied' : ''} onClick={copy} aria-label={`Copy company number ${number}`}>
        {copied ? 'Copied' : 'Copy'}
      </button>
    </p>
  )
}

export default function CompanyRow({ company: c, index }) {
  const slug = c.status.toLowerCase().replaceAll(' ', '-')

  return (
    <li className={`entry entry-${slug}`} style={{ '--i': Math.min(index, 7) }}>
      <p className="year" aria-hidden="true">
        <small>est.</small>
        {c.incorporated.slice(0, 4)}
      </p>

      <div className="body">
        <div className="entry-head">
          <h2>
            <Marked text={c.name} words={c.onOldName ? null : c.highlight} />
          </h2>
          <span className={`status status-${slug}`}>{c.status}</span>
        </div>

        {c.oldName && (
          <p className="old">
            formerly <Marked text={c.oldName} words={c.onOldName ? c.highlight : null} />
          </p>
        )}

        <dl>
          <div><dt>State</dt><dd>{c.state}</dd></div>
          <div><dt>Incorporated</dt><dd>{date(c.incorporated)}</dd></div>
          <div><dt>Paid-up capital</dt><dd>{capital(c.capital)}</dd></div>
          <div><dt>Type</dt><dd>{c.public ? 'Public' : 'Private'}</dd></div>
        </dl>

        <CopyNumber number={c.number} />

        {(c.matched || c.sameName > 0) && (
          <p className="notes">
            {c.matched && <span className="why">{c.matched}</span>}
            {c.sameName > 0 && (
              <span className="twin">
                {c.sameName} other {c.sameName === 1 ? 'company has' : 'companies have'} almost the same name. Check the state and number.
              </span>
            )}
          </p>
        )}
      </div>
    </li>
  )
}
