export type ApiError = {
  error: { code: string; message: string; details?: unknown }
}

const BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1'

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', ...(init.headers || {}) },
    ...init,
  })
  if (!res.ok) {
    let body: ApiError | null = null
    try { body = await res.json() } catch { /* ignore */ }
    throw body || { error: { code: 'HTTP_ERROR', message: res.statusText } }
  }
  if (res.status === 204) return undefined as T
  return res.json() as Promise<T>
}
