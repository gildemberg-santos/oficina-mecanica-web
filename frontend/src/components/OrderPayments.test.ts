import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { describe, expect, it } from 'vitest'
import { useAuthStore } from '@/stores/auth'
import type { Account, WorkOrder } from '@/types/models'
import OrderPayments from './OrderPayments.vue'

const render = (order: Partial<WorkOrder>) =>
  mount(OrderPayments, {
    props: { order: { paidCents: 0, balanceCents: 0, uncoveredCents: 0, ...order } as WorkOrder },
    global: { plugins: [createPinia()], stubs: { RouterLink: true } },
  })
const buttons = (order: Partial<WorkOrder>) =>
  render(order)
    .findAll('button:not(.help-button)')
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

it('com contas a receber desligada, leva à parcela que ainda é devida', () => {
  setActivePinia(createPinia())
  useAuthStore().user = { features: { receivables: false } } as Account
  const link = (balanceCents: number) =>
    mount(OrderPayments, {
      props: {
        order: {
          status: 'entregue',
          paidCents: 10,
          balanceCents,
          uncoveredCents: 0,
          receivables: [{ id: 'r', dueDate: '2027-01-01', balanceCents }],
        } as unknown as WorkOrder,
      },
      global: { stubs: { RouterLink: true } },
    }).find('router-link-stub[to="/receivables"]')
  expect(link(100).exists()).toBe(true)
  expect(link(0).exists()).toBe(false)
})
