import { describe, expect, it } from 'vitest'
import { CARDS, moveCard, orderedCards } from './dashboardCards'

describe('cartões do dashboard', () => {
  it('reordena somente dentro da seção', () => {
    const empty = { order: [], hidden: [] }
    expect(moveCard(empty, 'openWorkOrders', -1)).toBe(empty)
    expect(moveCard(empty, 'revenueDayCents', -1)).toBe(empty)
    const moved = moveCard(empty, 'pendingBudgets', -1)
    expect(orderedCards(moved)[0].key).toBe('pendingBudgets')
  })

  it('leva às canceladas do mês atual', () => {
    const card = CARDS.find((c) => c.key === 'cancelledWorkOrders')
    expect(card?.label).toBe('Canceladas no mês')
    expect(card?.to('2027-01-15')).toBe('/work-orders?status=cancelado&from=2027-01-01')
  })
})
