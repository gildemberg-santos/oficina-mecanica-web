import { afterEach, describe, expect, it, vi } from 'vitest'
import { api, apiList, query, setUnauthorizedHandler } from './http'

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

  it('envia arquivos sem converter para JSON', async () => {
    const fetch = respond(200, { data: 1 })
    vi.stubGlobal('fetch', fetch)
    const file = new Blob(['x'], { type: 'image/png' })
    await api('/x', 'PUT', file)
    expect(fetch.mock.calls[0][1].body).toBe(file)
    expect(fetch.mock.calls[0][1].headers['Content-Type']).toBe('image/png')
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

  it('desiste depois do limite e, nas escritas, pede para conferir', async () => {
    const fetch = vi.fn().mockRejectedValue(new DOMException('', 'TimeoutError'))
    vi.stubGlobal('fetch', fetch)
    await expect(api('/x')).rejects.toMatchObject({
      code: 'TIMEOUT',
      message: expect.stringContaining('Tente de novo'),
    })
    await expect(api('/x', 'POST', {})).rejects.toMatchObject({ message: expect.stringContaining('Confira se') })
    expect(fetch.mock.calls[0][1].signal).toBeInstanceOf(AbortSignal)
  })

  it('traduz a falha de rede e mostra o código do erro interno', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    await expect(api('/x')).rejects.toMatchObject({ message: 'Sem conexão com o servidor.' })
    vi.stubGlobal(
      'fetch',
      respond(500, { error: { code: 'INTERNAL_ERROR', message: 'Erro interno', requestId: 'r1' } }),
    )
    await expect(api('/x')).rejects.toMatchObject({ message: 'Erro interno (código r1)' })
  })

  it('devolve o total das listagens', async () => {
    vi.stubGlobal('fetch', respond(200, { data: [1], meta: { total: 30 } }))
    expect(await apiList('/x', { page: 2 })).toEqual({ items: [1], meta: { total: 30 } })
  })
})
