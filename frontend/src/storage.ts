const STORAGE_KEY = 'shortlink:codes'

export function loadTrackedCodes(): string[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

export function saveTrackedCodes(codes: string[]): void {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(codes))
}
