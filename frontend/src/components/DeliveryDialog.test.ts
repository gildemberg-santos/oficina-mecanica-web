import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import DeliveryDialog from './DeliveryDialog.vue'

const render = () => mount(DeliveryDialog, { props: { balance: 10000, busy: false } })
const amounts = (w: ReturnType<typeof render>) => w.findAll('input[inputmode="decimal"]')

describe('DeliveryDialog', () => {
  it('propõe receber tudo agora', async () => {
    const wrapper = render()
    await wrapper.find('form').trigger('submit')
    expect(wrapper.emitted('submit')).toEqual([
      [{ payments: [{ paymentMethod: 'dinheiro', amountCents: 10000 }], installments: [] }],
    ])
  })

  it('divide em duas formas e parcela o restante', async () => {
    const wrapper = render()
    await amounts(wrapper)[0].setValue('30,00')
    await wrapper.get('.link').trigger('click')
    await amounts(wrapper)[1].setValue('20,00')
    await wrapper.get('input[inputmode="numeric"]').setValue('2')
    await wrapper.get('input[type="date"]').setValue('2099-01-31')
    await wrapper.find('form').trigger('submit')
    expect(wrapper.emitted('submit')![0][0]).toEqual({
      payments: [
        { paymentMethod: 'dinheiro', amountCents: 3000 },
        { paymentMethod: 'pix', amountCents: 2000 },
      ],
      installments: [
        { dueDate: '2099-01-31', amountCents: 2500 },
        { dueDate: '2099-02-28', amountCents: 2500 },
      ],
    })
  })

  it('aceita fiado integral e recusa valor acima do saldo', async () => {
    const wrapper = render()
    await amounts(wrapper)[0].setValue('100,01')
    await wrapper.find('form').trigger('submit')
    expect(wrapper.text()).toContain('passam do saldo')
    expect(wrapper.emitted('submit')).toBeUndefined()

    await amounts(wrapper)[0].setValue('0')
    await wrapper.find('form').trigger('submit')
    expect(wrapper.emitted('submit')![0][0]).toMatchObject({ payments: [], installments: [{ amountCents: 10000 }] })
  })
})

it('sem contas a receber, exige receber tudo agora', async () => {
  const wrapper = mount(DeliveryDialog, { props: { balance: 10000, busy: false, cashOnly: true } })
  await amounts(wrapper)[0].setValue('30,00')
  expect(wrapper.find('input[type="date"]').exists()).toBe(false)
  expect(wrapper.text().replace(/\u00a0/g, ' ')).toContain('Falta receber R$ 70,00')
  await wrapper.find('form').trigger('submit')
  expect(wrapper.emitted('submit')).toBeUndefined()
})
