import { useEffect, useState } from 'react'
import { getStats, shortUrl, type LinkStats } from './api'

type Entry =
  | { status: 'loading' }
  | { status: 'error' }
  | { status: 'gone' }
  | { status: 'ready'; stats: LinkStats }

export function LinkList({
  codes,
  onRemove,
}: {
  codes: string[]
  onRemove: (code: string) => void
}) {
  const [entries, setEntries] = useState<Record<string, Entry>>({})

  useEffect(() => {
    for (const code of codes) {
      refresh(code)
    }
  }, [codes])

  async function refresh(code: string) {
    setEntries((prev) => ({ ...prev, [code]: { status: 'loading' } }))
    try {
      const stats = await getStats(code)
      setEntries((prev) => ({
        ...prev,
        [code]: stats ? { status: 'ready', stats } : { status: 'gone' },
      }))
    } catch {
      setEntries((prev) => ({ ...prev, [code]: { status: 'error' } }))
    }
  }

  if (codes.length === 0) {
    return <p className="empty">No links yet — create one above.</p>
  }

  return (
    <ul className="links">
      {codes.map((code) => {
        const entry = entries[code]
        return (
          <li key={code} className="link-card">
            <div className="code">{code}</div>
            {entry?.status === 'ready' && (
              <>
                <div className="url">{entry.stats.url}</div>
                <div className="meta">
                  <span>{entry.stats.hit_count} hits</span>
                  {entry.stats.expires_at && (
                    <span>expires {new Date(entry.stats.expires_at).toLocaleString()}</span>
                  )}
                  {entry.stats.last_accessed_at && (
                    <span>
                      last hit {new Date(entry.stats.last_accessed_at).toLocaleString()}
                    </span>
                  )}
                </div>
              </>
            )}
            {entry?.status === 'loading' && <div className="meta">Loading…</div>}
            {entry?.status === 'gone' && <div className="meta">Expired or not found</div>}
            {entry?.status === 'error' && <div className="meta">Failed to load</div>}
            <div className="actions">
              <a href={shortUrl(code)} target="_blank" rel="noreferrer">
                {shortUrl(code)}
              </a>
              <button type="button" className="secondary" onClick={() => refresh(code)}>
                Refresh
              </button>
              <button type="button" className="secondary" onClick={() => onRemove(code)}>
                Remove
              </button>
            </div>
          </li>
        )
      })}
    </ul>
  )
}
