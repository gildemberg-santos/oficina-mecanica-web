import type { ListMeta, ListResult } from '@/types/models'

export const BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1'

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

/** Consultas podem ser repetidas; ao desistir delas, basta tentar de novo. */
const READ_TIMEOUT_MS = 20_000
/** Maior que o limite do servidor (30 s): desistir antes deixaria em dúvida o que foi gravado. */
const WRITE_TIMEOUT_MS = 60_000

function connectionError(e: unknown, write: boolean): unknown {
  const name = (e as Error)?.name
  const check = write ? ' Confira se a alteração foi salva antes de repetir.' : ''
  if (name === 'TimeoutError')
    return new ApiError(`O servidor demorou a responder.${check || ' Tente de novo em instantes.'}`, 'TIMEOUT', 0)
  // O fetch usa TypeError para falhas de rede, com mensagem em inglês.
  if (name === 'TypeError') return new ApiError(`Sem conexão com o servidor.${check}`, 'NETWORK_ERROR', 0)
  return e
}

interface Payload<T> {
  data: T
  meta?: ListMeta
}

async function request<T>(
  path: string,
  method = 'GET',
  body?: unknown,
  extraHeaders: Record<string, string> = {},
): Promise<Payload<T>> {
  const write = method !== 'GET'
  const headers: Record<string, string> = { ...extraHeaders }
  if (write) headers['X-CSRF-Token'] = csrfToken()
  const file = body instanceof Blob
  if (body !== undefined) headers['Content-Type'] = file ? body.type : 'application/json'
  let res: Response
  let text: string
  try {
    res = await fetch(`${BASE}${path}`, {
      method,
      headers,
      credentials: 'include',
      body: body === undefined || file ? body : JSON.stringify(body),
      signal: AbortSignal.timeout(write ? WRITE_TIMEOUT_MS : READ_TIMEOUT_MS),
    })
    // O limite vale também para a leitura do corpo.
    text = await res.text()
  } catch (e) {
    throw connectionError(e, write)
  }
  if (res.status === 204) return { data: undefined as T }
  const payload = parse(text)
  if (!res.ok) {
    if (res.status === 401 && path !== '/auth/login') onUnauthorized()
    const { message = 'Falha na requisição', code = 'HTTP_ERROR', requestId } = payload?.error ?? {}
    // O código permite achar o erro no log do servidor.
    throw new ApiError(requestId ? `${message} (código ${requestId})` : message, code, res.status)
  }
  if (!payload) throw new ApiError('Resposta inválida do servidor', 'INVALID_RESPONSE', res.status)
  return payload
}

function parse(text: string) {
  try {
    return JSON.parse(text)
  } catch {
    return null
  }
}

export async function api<T>(
  path: string,
  method = 'GET',
  body?: unknown,
  headers?: Record<string, string>,
): Promise<T> {
  return (await request<T>(path, method, body, headers)).data
}

/** Listagem com o total do filtro; `page` e `pageSize` nos parâmetros trazem só uma página. */
export async function apiList<T>(path: string, params: object = {}): Promise<ListResult<T>> {
  const { data, meta } = await request<T[]>(`${path}${query(params)}`)
  return { items: data, meta: meta ?? { total: data.length } }
}
