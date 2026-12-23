import { createPinia, setActivePinia } from 'pinia'
import { afterEach, expect, it, vi } from 'vitest'
import { useReceivableStore } from './useReceivableStore'

afterEach(() => vi.unstubAllGlobals())

it('recarrega a lista com o mesmo filtro depois de receber', async () => {
  const fetch = vi.fn().mockImplementation(async () => new Response(JSON.stringify({ data: [] })))
  vi.stubGlobal('fetch', fetch)
  setActivePinia(createPinia())
  const store = useReceivableStore()
  await store.fetch({ status: 'vencida' })
  await store.receive('r1', { amountCents: 100, paymentMethod: 'pix' })
  const urls = fetch.mock.calls.map(([url]) => String(url))
  expect(urls[1]).toContain('/receivables/r1/payments')
  expect(urls[2]).toBe(urls[0])
  expect(urls[2]).toContain('status=vencida')
})
