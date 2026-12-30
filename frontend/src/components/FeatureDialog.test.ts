import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it, vi } from 'vitest'
import { featuresApi } from '@/services/endpoints'
import type { CompanyOverview } from '@/types/models'
import FeatureDialog from './FeatureDialog.vue'

const list = () => [
  { key: 'a', name: 'Função A', description: 'Faz A.', enabled: true },
  { key: 'b', name: 'Função B', description: 'Faz B.', enabled: false },
]
beforeEach(() => {
  setActivePinia(createPinia())
  vi.restoreAllMocks()
})
async function render(company?: Partial<CompanyOverview>) {
  const w = mount(FeatureDialog, { props: { company: company as CompanyOverview | undefined } })
  await flushPromises()
  return w
}
async function submit(w: Awaited<ReturnType<typeof render>>) {
  await w.get('form').trigger('submit')
  await flushPromises()
}

it('muda só as chaves gerais alteradas', async () => {
  vi.spyOn(featuresApi, 'list').mockResolvedValue(list())
  const set = vi.spyOn(featuresApi, 'set').mockResolvedValue(undefined)
  const w = await render()
  expect((w.get('[name="b"]').element as HTMLSelectElement).value).toBe('off')
  await w.get('[name="b"]').setValue('on')
  await submit(w)
  expect(set.mock.calls).toEqual([['b', true]])
  expect(w.emitted('saved')).toHaveLength(1)
})

it('envia só as exceções da empresa e deixa o resto seguir a geral', async () => {
  vi.spyOn(featuresApi, 'list').mockResolvedValue(list())
  const setCompany = vi.spyOn(featuresApi, 'setCompany').mockResolvedValue(undefined)
  const w = await render({ id: 'c1', name: 'Empresa', featureOverrides: { a: false } })
  expect(w.text()).toContain('Seguir a geral (desligada)')
  expect((w.get('[name="a"]').element as HTMLSelectElement).value).toBe('off')
  await w.get('[name="a"]').setValue('')
  await w.get('[name="b"]').setValue('on')
  await submit(w)
  expect(setCompany).toHaveBeenCalledWith('c1', { b: true })
})

it('avisa quando não carrega e deixa tentar de novo', async () => {
  vi.spyOn(featuresApi, 'list').mockRejectedValueOnce(new Error('Sem conexão')).mockResolvedValue(list())
  const w = await render()
  expect(w.get('[role="alert"]').text()).toContain('Não foi possível')
  await w
    .findAll('button')
    .find((b) => b.text() === 'Tentar de novo')!
    .trigger('click')
  await flushPromises()
  expect(w.text()).toContain('Função A')
})

it('fica aberto quando a gravação falha', async () => {
  vi.spyOn(featuresApi, 'list').mockResolvedValue(list())
  vi.spyOn(featuresApi, 'set').mockRejectedValue(new Error('Sem conexão'))
  const w = await render()
  await w.get('[name="a"]').setValue('off')
  await submit(w)
  expect(w.emitted('saved')).toBeUndefined()
})
