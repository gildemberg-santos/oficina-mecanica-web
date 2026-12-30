import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it, vi } from 'vitest'
import { workOrdersApi } from '@/services/endpoints'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/useUiStore'
import type { Account, Inspection, WorkOrder } from '@/types/models'
import { toPhoto } from '@/utils/image'
import OrderInspection from './OrderInspection.vue'

vi.mock('@/utils/image', () => ({ toPhoto: vi.fn() }))

const photo = (id: string, item = '') => ({ id, item, createdAt: '2026-12-29T10:00:00Z' })
const inspection = (extra: Partial<Inspection> = {}): Inspection => ({
  fuel: 'meio',
  items: [{ code: 'lataria', state: 'avaria', note: 'risco' }],
  belongings: '',
  notes: '',
  updatedAt: '2026-12-29T10:00:00Z',
  photos: [],
  ...extra,
})
const render = (order: Partial<WorkOrder> = {}) =>
  mount(OrderInspection, { props: { order: { id: 'o1', status: 'aberto', ...order } as WorkOrder } })
type Wrapper = ReturnType<typeof render>
const button = (wrapper: Wrapper, text: string) => wrapper.findAll('button').find((b) => b.text().includes(text))

async function choose(wrapper: Wrapper, count: number) {
  const input = wrapper.find('input[type="file"]')
  const files = Array.from({ length: count }, (_, i) => new File(['x'], `${i}.jpg`))
  Object.defineProperty(input.element, 'files', { value: files, configurable: true })
  await input.trigger('change')
  await flushPromises()
}

beforeEach(() => {
  vi.restoreAllMocks()
  setActivePinia(createPinia())
})

it('preenche o checklist e envia só o que foi conferido', async () => {
  const save = vi.spyOn(workOrdersApi, 'saveInspection').mockResolvedValue({} as WorkOrder)
  const wrapper = render()
  await button(wrapper, 'Preencher vistoria')!.trigger('click')
  await wrapper.get('[name="fuel"]').setValue('cheio')
  await wrapper.get('[name="lataria"][value="avaria"]').setValue()
  await wrapper.get('[aria-label="Observação: Lataria e pintura"]').setValue('risco')
  // Uma resposta marcada por engano pode voltar a "não conferido".
  await wrapper.get('[name="som"][value="ok"]').setValue()
  await wrapper.get('[aria-label="Limpar resposta: Som e multimídia"]').trigger('click')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(save).toHaveBeenCalledWith('o1', {
    fuel: 'cheio',
    belongings: '',
    notes: '',
    updatedAt: null,
    items: [{ code: 'lataria', state: 'avaria', note: 'risco' }],
  })
  expect(wrapper.find('form').exists()).toBe(false)
})

it('mantém o formulário aberto quando outra pessoa já alterou a vistoria', async () => {
  vi.spyOn(workOrdersApi, 'saveInspection').mockRejectedValue(new Error('alterada por outra pessoa'))
  const notify = vi.spyOn(useUiStore(), 'notify')
  const wrapper = render({ inspection: inspection() })
  await button(wrapper, 'Editar vistoria')!.trigger('click')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(notify).toHaveBeenCalledWith('alterada por outra pessoa', true)
  expect(wrapper.find('form').exists()).toBe(true)
})

it('envia as fotos convertidas, ligadas ao item, dentro do limite', async () => {
  const jpeg = new Blob(['jpeg'])
  vi.mocked(toPhoto).mockResolvedValue(jpeg)
  const add = vi.spyOn(workOrdersApi, 'addPhoto').mockResolvedValue({} as WorkOrder)
  const notify = vi.spyOn(useUiStore(), 'notify')
  const wrapper = render({ inspection: inspection({ photos: Array.from({ length: 10 }, (_, i) => photo(`f${i}`)) }) })
  await wrapper.get('[name="photoItem"]').setValue('pneus')
  await choose(wrapper, 3)
  expect(add).not.toHaveBeenCalled()
  expect(notify).toHaveBeenCalledWith(expect.stringContaining('Cabem mais 2'), true)
  await choose(wrapper, 2)
  expect(add.mock.calls).toEqual([
    ['o1', jpeg, 'pneus'],
    ['o1', jpeg, 'pneus'],
  ])
})

it('amplia e remove uma foto depois de confirmar', async () => {
  const remove = vi.spyOn(workOrdersApi, 'removePhoto').mockResolvedValue({} as WorkOrder)
  const confirm = vi.spyOn(useUiStore(), 'confirm').mockResolvedValue(false)
  const wrapper = render({ inspection: inspection({ photos: [photo('f1', 'pneus')] }) })
  await wrapper.get('[aria-label="Ampliar foto 1: Pneus e rodas"]').trigger('click')
  expect(wrapper.get('[role="dialog"] img').attributes('src')).toContain('/work-orders/o1/inspection/photos/f1')
  await button(wrapper, 'Remover foto')!.trigger('click')
  expect(remove).not.toHaveBeenCalled()
  confirm.mockResolvedValue(true)
  await button(wrapper, 'Remover foto')!.trigger('click')
  await flushPromises()
  expect(remove).toHaveBeenCalledWith('o1', 'f1')
  expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
})

it('OS finalizada só mostra a vistoria, e nada quando não houve', () => {
  const closed = render({ status: 'entregue', inspection: inspection({ photos: [photo('f1')] }) })
  expect(closed.text()).toContain('Lataria e pintura (risco)')
  expect(button(closed, 'Editar vistoria')).toBeUndefined()
  expect(closed.find('input[type="file"]').exists()).toBe(false)
  expect(render({ status: 'entregue' }).find('section').exists()).toBe(false)
})

it('desligada, mostra a vistoria já feita sem deixar editar', () => {
  useAuthStore().user = { features: { inspection: false } } as Account
  const wrapper = render({ inspection: inspection() })
  expect(wrapper.text()).toContain('risco')
  expect(wrapper.findAll('button').some((b) => /vistoria|fotos/i.test(b.text()))).toBe(false)
  expect(render().find('button').exists()).toBe(false)
})
