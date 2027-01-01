import { describe, expect, it } from 'vitest'
import { moveCard, orderedCards } from './dashboardCards'

describe('cartões do dashboard', () => {
  it('reordena somente dentro da seção', () => {
    const empty = { order: [], hidden: [] }
    expect(moveCard(empty, 'openWorkOrders', -1)).toBe(empty)
    expect(moveCard(empty, 'revenueMonthCents', -1)).toBe(empty)
    const moved = moveCard(empty, 'pendingBudgets', -1)
    const other = orderedCards(moved).filter((c) => c.section === 'other')
    expect(other[0].key).toBe('pendingBudgets')
  })
})
