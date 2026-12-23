import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { describe, expect, it } from 'vitest'
import type { WorkOrder } from '@/types/models'
import OrderPayments from './OrderPayments.vue'

const render = (order: Partial<WorkOrder>) =>
  mount(OrderPayments, {
    props: { order: { paidCents: 0, balanceCents: 0, uncoveredCents: 0, ...order } as WorkOrder },
    global: { plugins: [createPinia()] },
  })
const buttons = (order: Partial<WorkOrder>) =>
  render(order)
    .findAll('button')
    .map((b) => b.text())

describe('OrderPayments', () => {
  it('oferece sinal e devolução só quando cabem', () => {
    expect(buttons({ status: 'aberto', balanceCents: 100 })).toEqual(['Registrar sinal'])
    expect(buttons({ status: 'pronto', balanceCents: 50, paidCents: 50 })).toEqual(['Registrar sinal', 'Devolver'])
    expect(buttons({ status: 'cancelado', paidCents: 50 })).toEqual(['Devolver'])
    expect(buttons({ status: 'entregue', paidCents: 50 })).toEqual([])
  })

  it('avisa quando a OS entregue tem valor sem lançamento', () => {
    const order = { status: 'entregue' as const, uncoveredCents: 100, balanceCents: 100, payments: [], receivables: [] }
    expect(
      render({ ...order, paidCents: 10, receivables: [{ id: 'r', dueDate: '2027-01-01' } as never] }).text(),
    ).toContain('sem lançamento')
  })
})
