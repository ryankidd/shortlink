import { useState } from 'react'
import { ApiError, createLink, type Link } from './api'

export function LinkForm({ onCreated }: { onCreated: (link: Link) => void }) {
  const [url, setUrl] = useState('')
  const [code, setCode] = useState('')
  const [ttlSeconds, setTtlSeconds] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      const link = await createLink({
        url,
        code: code.trim(),
        ttlSeconds: ttlSeconds ? Number(ttlSeconds) : undefined,
      })
      onCreated(link)
      setUrl('')
      setCode('')
      setTtlSeconds('')
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to create link')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form onSubmit={handleSubmit}>
      <div>
        <label htmlFor="url">URL</label>
        <input
          id="url"
          type="url"
          required
          placeholder="https://example.com/some/page"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
        />
      </div>
      <div className="field-row">
        <div>
          <label htmlFor="code">Custom alias (optional)</label>
          <input
            id="code"
            type="text"
            placeholder="my-page"
            value={code}
            onChange={(e) => setCode(e.target.value)}
          />
        </div>
        <div>
          <label htmlFor="ttl">Expires after, seconds (optional)</label>
          <input
            id="ttl"
            type="number"
            min={1}
            placeholder="3600"
            value={ttlSeconds}
            onChange={(e) => setTtlSeconds(e.target.value)}
          />
        </div>
      </div>
      {error && <p className="error">{error}</p>}
      <button type="submit" disabled={submitting}>
        {submitting ? 'Creating…' : 'Shorten'}
      </button>
    </form>
  )
}
