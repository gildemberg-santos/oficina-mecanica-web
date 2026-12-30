import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useUiStore } from '@/stores/useUiStore'
import PublicBudgetView from './PublicBudgetView.vue'

vi.mock('vue-router', () => ({ useRoute: () => ({ hash: '#token-falso' }) }))

const item = (description: string, totalCents: number) => ({
  type: 'servico',
  description,
  quantity: 1,
  unitPriceCents: totalCents,
  totalCents,
})
const pending = {
  state: 'pendente',
  number: 7,
  companyName: 'Oficina A',
  companyPhone: '(85) 3333-0000',
  validUntil: '2027-01-09',
  items: [item('Óleo', 5000), item('Freio', 8000)],
  totalCents: 13000,
  updatedAt: 'v1',
}
const reply = (data: object, status = 200) =>
  new Response(JSON.stringify(status === 200 ? { data } : { error: data }), { status })
const fetchMock = vi.fn()

async function render(...replies: Response[]) {
  replies.forEach((r) => fetchMock.mockResolvedValueOnce(r))
  const wrapper = mount(PublicBudgetView)
  await flushPromises()
  return wrapper
}

describe('PublicBudgetView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    fetchMock.mockReset()
    vi.stubGlobal('fetch', fetchMock)
    vi.spyOn(useUiStore(), 'confirm').mockResolvedValue(true)
  })
  afterEach(() => vi.unstubAllGlobals())

  it('envia só os itens marcados e a versão avaliada, com o token fora da URL', async () => {
    const answered = { ...pending, state: 'respondido', items: undefined, result: 'aprovado_parcial' }
    const wrapper = await render(reply(pending), reply({ ...answered, answeredAt: '2026-12-30T12:00:00Z' }))
    await wrapper.findAll('input[type="checkbox"]')[1].setValue(false)
    expect(wrapper.get('[data-testid="public-total"]').text()).toContain('50,00')
    await wrapper.get('.btn-primary').trigger('click')
    await flushPromises()
    const [url, options] = fetchMock.mock.calls[1]
    expect(url).toBe('/api/v1/public/budget/approve')
    expect(options.headers['X-Budget-Token']).toBe('token-falso')
    expect(JSON.parse(options.body)).toEqual({ approvedItems: [0], note: '', updatedAt: 'v1' })
    expect(wrapper.text()).toContain('Orçamento aprovado em parte')
    expect(wrapper.find('.btn-primary').exists()).toBe(false)
  })

  it('exige ao menos um item e mostra a situação atual quando a resposta falha', async () => {
    const wrapper = await render(
      reply(pending),
      reply({ code: 'CONFLICT', message: 'A oficina alterou este orçamento' }, 409),
      reply({ ...pending, state: 'alterado', items: undefined }),
    )
    for (const box of wrapper.findAll('input[type="checkbox"]')) await box.setValue(false)
    expect(wrapper.get('.btn-primary').attributes('disabled')).toBeDefined()
    await wrapper.get('.btn-danger').trigger('click')
    await flushPromises()
    expect(fetchMock.mock.calls[1][0]).toBe('/api/v1/public/budget/refuse')
    expect(wrapper.text()).toContain('Peça o novo link')
  })

  it('mostra o erro de um link inválido', async () => {
    const wrapper = await render(reply({ code: 'NOT_FOUND', message: 'Link inválido ou cancelado' }, 404))
    expect(wrapper.get('[role="alert"]').text()).toContain('Link inválido')
  })
})
