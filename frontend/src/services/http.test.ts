import { afterEach, describe, expect, it, vi } from 'vitest'
import { api, query, setUnauthorizedHandler } from './http'

const respond = (status: number, body: unknown) =>
  vi.fn().mockResolvedValue(new Response(status === 204 ? null : JSON.stringify(body), { status }))

afterEach(() => vi.unstubAllGlobals())

describe('api', () => {
  it('envia o token CSRF nas escritas', async () => {
    document.cookie = 'om_csrf=abc'
    const fetch = respond(200, { data: 1 })
    vi.stubGlobal('fetch', fetch)
    expect(await api('/x', 'POST', { a: 1 })).toBe(1)
    expect(fetch.mock.calls[0][1].headers['X-CSRF-Token']).toBe('abc')
  })

  it('converte erros e avisa sobre sessão expirada', async () => {
    const handler = vi.fn()
    setUnauthorizedHandler(handler)
    vi.stubGlobal('fetch', respond(401, { error: { code: 'UNAUTHORIZED', message: 'Não autenticado' } }))
    await expect(api('/x')).rejects.toMatchObject({ status: 401, message: 'Não autenticado' })
    expect(handler).toHaveBeenCalled()
  })

  it('aceita 204 e monta query sem vazios', async () => {
    vi.stubGlobal('fetch', respond(204, null))
    expect(await api('/x', 'DELETE')).toBeUndefined()
    expect(query({ a: '', b: true, c: 'x y' })).toBe('?b=true&c=x+y')
  })
})
