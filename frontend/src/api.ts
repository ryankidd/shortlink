const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080'

export interface Link {
  code: string
  url: string
  expires_at?: string
}

export interface LinkStats {
  code: string
  url: string
  created_at: string
  expires_at?: string
  hit_count: number
  last_accessed_at?: string
}

export class ApiError extends Error {}

async function readError(res: Response): Promise<never> {
  const body = await res.text()
  throw new ApiError(body || `request failed with status ${res.status}`)
}

export async function createLink(input: {
  url: string
  code?: string
  ttlSeconds?: number
}): Promise<Link> {
  const res = await fetch(`${API_BASE_URL}/links`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      url: input.url,
      code: input.code || undefined,
      ttl_seconds: input.ttlSeconds || undefined,
    }),
  })
  if (!res.ok) return readError(res)
  return res.json()
}

export async function getStats(code: string): Promise<LinkStats | null> {
  const res = await fetch(`${API_BASE_URL}/links/${encodeURIComponent(code)}/stats`)
  if (res.status === 404) return null
  if (!res.ok) return readError(res)
  return res.json()
}

export function shortUrl(code: string): string {
  return `${API_BASE_URL}/${code}`
}
