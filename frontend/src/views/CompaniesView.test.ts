import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { expect, it, vi } from 'vitest'
import { featuresApi } from '@/services/endpoints'
import { useCompanyStore } from '@/stores/useCrudStore'
import type { CompanyOverview } from '@/types/models'
import CompaniesView from './CompaniesView.vue'

vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }), useRoute: () => ({ query: {} }) }))

it('abre as funcionalidades de todas e as de uma empresa, e recarrega ao salvar', async () => {
  setActivePinia(createPinia())
  const store = useCompanyStore()
  const fetch = vi.spyOn(store, 'fetch').mockResolvedValue(undefined)
  store.items = [{ id: 'c1', name: 'Empresa Um', active: true, featureOverrides: {} }] as unknown as CompanyOverview[]
  const list = [{ key: 'a', name: 'Função A', description: 'Faz A.', enabled: true }]
  vi.spyOn(featuresApi, 'list').mockResolvedValue(list)
  const setCompany = vi.spyOn(featuresApi, 'setCompany').mockResolvedValue(undefined)
  const w = mount(CompaniesView, { global: { stubs: { RouterLink: true } } })
  const open = async (label?: string) => {
    const found = w.findAll('button').filter((b) => b.text() === 'Funcionalidades')
    await found.find((b) => b.attributes('aria-label') === label)!.trigger('click')
    await flushPromises()
  }
  await open()
  expect(w.get('[role="dialog"]').text()).toContain('Vale para todas as empresas')
  await w.get('[aria-label="Fechar"]').trigger('click')

  await open('Funcionalidades de Empresa Um')
  await w.get('[name="a"]').setValue('off')
  fetch.mockClear()
  await w.get('[role="dialog"] form').trigger('submit')
  await flushPromises()
  expect(setCompany).toHaveBeenCalledWith('c1', { a: false })
  expect(fetch).toHaveBeenCalled()
  expect(w.find('[role="dialog"]').exists()).toBe(false)
})
