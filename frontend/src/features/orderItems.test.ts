import { describe, expect, it } from 'vitest'
import type { CatalogItem } from '@/types/models'
import { addItem, directMatch, previewTotal, toPayload, type DraftItem } from './orderItems'

const item = (over: Partial<CatalogItem>): CatalogItem => ({
  type: 'produto',
  refId: 'p1',
  sku: 'FIL-0001',
  code: '',
  description: 'Filtro',
  unitPriceCents: 3500,
  ...over,
})

describe('itens da OS', () => {
  it('soma a quantidade do item repetido', () => {
    const items: DraftItem[] = []
    addItem(items, item({}))
    addItem(items, item({}))
    addItem(items, item({ type: 'servico', sku: '', description: 'Troca', unitPriceCents: 8000 }))
    expect(items.map((i) => i.quantity)).toEqual(['2', '1'])
    expect(previewTotal(items)).toBe(15000)
    expect(toPayload(items)?.[0]).toEqual({ type: 'produto', refId: 'p1', quantity: 2, unitPriceCents: 3500 })
  })

  it('recusa valores inválidos', () => {
    expect(toPayload([{ type: 'produto', refId: 'p', description: '', quantity: '0', price: '1' }])).toBeNull()
    expect(toPayload([{ type: 'produto', refId: 'p', description: '', quantity: '1', price: 'x' }])).toBeNull()
  })

  it('só adiciona direto quando não há dúvida', () => {
    const a = item({})
    const b = item({ refId: 'p2', sku: 'FIL-00010', code: '789' })
    expect(directMatch([a, b], ' fil-0001 ')).toBe(a)
    expect(directMatch([a, b], '789')).toBe(b)
    expect(directMatch([a, b], 'filtro')).toBeUndefined()
    expect(directMatch([a], 'filtro')).toBe(a)
    expect(directMatch([a], '')).toBeUndefined()
    // O código do fabricante pode se repetir.
    expect(directMatch([item({ code: '789' }), b], '789')).toBeUndefined()
  })
})
