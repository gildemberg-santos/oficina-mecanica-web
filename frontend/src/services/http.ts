const BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1'

export class ApiError extends Error {
  constructor(
    message: string,
    readonly code: string,
    readonly status: number,
  ) {
    super(message)
  }
}

let onUnauthorized = () => {}
export function setUnauthorizedHandler(handler: () => void) {
  onUnauthorized = handler
}

function csrfToken(): string {
  return /(?:^|;\s*)om_csrf=([^;]*)/.exec(document.cookie)?.[1] ?? ''
}

export function query(params: object): string {
  const sp = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) if (value) sp.set(key, String(value))
  const s = sp.toString()
  return s ? `?${s}` : ''
}

export async function api<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const headers: Record<string, string> = {}
  if (method !== 'GET') headers['X-CSRF-Token'] = csrfToken()
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  const res = await fetch(`${BASE}${path}`, {
    method,
    headers,
    credentials: 'include',
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (res.status === 204) return undefined as T
  const payload = await res.json().catch(() => null)
  if (!res.ok) {
    if (res.status === 401 && path !== '/auth/login') onUnauthorized()
    throw new ApiError(
      payload?.error?.message || 'Falha na requisição',
      payload?.error?.code || 'HTTP_ERROR',
      res.status,
    )
  }
  return payload.data as T
}
