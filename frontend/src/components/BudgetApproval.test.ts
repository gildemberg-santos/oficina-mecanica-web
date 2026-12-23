import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { WorkOrder } from '@/types/models'
import BudgetApproval from './BudgetApproval.vue'

const item = (description: string, totalCents: number) => ({ type: 'servico', description, totalCents })
const render = (expired = false) =>
  mount(BudgetApproval, {
    props: {
      busy: false,
      order: { items: [item('Óleo', 5000), item('Freio', 8000)], expired } as unknown as WorkOrder,
    },
  })

describe('BudgetApproval', () => {
  it('envia só os itens aprovados e exige ao menos um', async () => {
    const wrapper = render()
    const [oil, brake] = wrapper.findAll('input[type="checkbox"]')
    expect(wrapper.text()).toContain('130,00')
    await brake.setValue(false)
    expect(wrapper.get('[data-testid="approved-total"]').text()).toContain('50,00')
    await wrapper.get('.btn-primary').trigger('click')
    expect(wrapper.emitted('approve')).toEqual([[[0], '']])
    await oil.setValue(false)
    expect(wrapper.get('.btn-primary').attributes('disabled')).toBeDefined()
  })

  it('vencido não pode ser aprovado, só recusado', async () => {
    const wrapper = render(true)
    expect(wrapper.find('.btn-primary').exists()).toBe(false)
    await wrapper.get('input').setValue('desistiu')
    await wrapper.get('.btn-danger').trigger('click')
    expect(wrapper.emitted('refuse')).toEqual([['desistiu']])
  })
})
