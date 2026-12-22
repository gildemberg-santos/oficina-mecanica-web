import { describe, expect, it } from 'vitest'
import { moveCard, orderedCards } from './dashboardCards'

describe('cartões do dashboard', () => {
  it('reordena somente dentro da seção', () => {
    const empty = { order: [], hidden: [] }
    expect(moveCard(empty, 'openWorkOrders', -1)).toBe(empty)
    expect(moveCard(empty, 'revenueDayCents', -1)).toBe(empty)
    const moved = moveCard(empty, 'inProgressWorkOrders', -1)
    expect(orderedCards(moved)[0].key).toBe('inProgressWorkOrders')
  })
})
