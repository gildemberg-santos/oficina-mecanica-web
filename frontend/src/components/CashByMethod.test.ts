import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import CashByMethod from './CashByMethod.vue'

it('separa o dinheiro da gaveta das demais formas de pagamento', () => {
  const byMethod = [
    { paymentMethod: 'dinheiro' as const, entriesCents: 500, exitsCents: 200, balanceCents: 300 },
    { paymentMethod: 'pix' as const, entriesCents: 700, exitsCents: 0, balanceCents: 700 },
  ]
  const wrapper = mount(CashByMethod, {
    props: { summary: { entriesCents: 1200, exitsCents: 200, balanceCents: 2000, drawerCents: 1300, byMethod } },
  })
  const rows = wrapper.findAll('dl > div').map((r) => r.text().replace(/\s/g, ' '))
  expect(rows).toEqual(['Dinheiro na gaveta:R$ 13,00', 'Pix:R$ 7,00'])
})
