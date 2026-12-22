import { describe, expect, it } from 'vitest'
import { addItem, previewTotal, toPayload, type DraftItem } from './orderItems'

describe('itens da OS', () => {
  it('soma a quantidade do item repetido', () => {
    const items: DraftItem[] = []
    addItem(items, 'produto', 'p1', 'Filtro', 3500)
    addItem(items, 'produto', 'p1', 'Filtro', 3500)
    addItem(items, 'servico', 'p1', 'Troca', 8000)
    expect(items.map((i) => i.quantity)).toEqual(['2', '1'])
    expect(previewTotal(items)).toBe(15000)
    expect(toPayload(items)?.[0]).toEqual({ type: 'produto', refId: 'p1', quantity: 2, unitPriceCents: 3500 })
  })

  it('recusa valores inválidos', () => {
    expect(toPayload([{ type: 'produto', refId: 'p', description: '', quantity: '0', price: '1' }])).toBeNull()
    expect(toPayload([{ type: 'produto', refId: 'p', description: '', quantity: '1', price: 'x' }])).toBeNull()
  })
})
