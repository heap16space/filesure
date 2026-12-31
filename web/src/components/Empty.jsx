// Shown when there are no rows. It always offers a next step.
export default function Empty({ data, params, update }) {
  if (data.elsewhere > 0) {
    const chosen = [params.state, params.status].filter(Boolean).join(', ')
    return (
      <div className="empty">
        <h2>Nothing matches with these filters: {chosen}</h2>
        <p>
          {data.elsewhere} {data.elsewhere === 1 ? 'company matches' : 'companies match'} without your filters.
        </p>
        <button type="button" className="primary" onClick={() => update({ state: '', status: '' })}>
          Remove filters
        </button>
      </div>
    )
  }

  return (
    <div className="empty">
      <h2>No company found</h2>
      {data.closest.length > 0 && (
        <>
          <p>Did you mean one of these?</p>
          <ul className="suggestions">
            {data.closest.map((name) => (
              <li key={name}>
                <button type="button" onClick={() => update({ q: name, state: '', status: '' })}>{name}</button>
              </li>
            ))}
          </ul>
        </>
      )}
      <p>You can also try:</p>
      <ul>
        <li>one distinctive word, such as the first word of the name</li>
        <li>a name the company used before</li>
        <li>the company number, or just its last 6 digits</li>
      </ul>
      <button type="button" onClick={() => update({ q: '', state: '', status: '' })}>See all companies</button>
    </div>
  )
}
