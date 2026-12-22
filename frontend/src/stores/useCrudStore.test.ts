import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useClientStore } from './useCrudStore'

beforeEach(() => setActivePinia(createPinia()))
afterEach(() => vi.unstubAllGlobals())

describe('store de cadastro', () => {
  it('carrega, salva e recarrega com o mesmo filtro', async () => {
    const fetch = vi.fn().mockImplementation(async () => new Response(JSON.stringify({ data: [{ id: '1' }] })))
    vi.stubGlobal('fetch', fetch)
    const store = useClientStore()
    await store.fetch({ q: 'ana' })
    await store.save(null, { name: 'Ana' })
    expect(store.items).toHaveLength(1)
    expect(fetch.mock.calls.map((c) => [c[0], c[1].method])).toEqual([
      ['/api/v1/clients?q=ana', 'GET'],
      ['/api/v1/clients', 'POST'],
      ['/api/v1/clients?q=ana', 'GET'],
    ])
  })

  it('expõe o erro', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('sem rede')))
    const store = useClientStore()
    await store.fetch({})
    expect(store.error).toBe('sem rede')
    expect(store.loading).toBe(false)
  })
})
