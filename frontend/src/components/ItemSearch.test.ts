import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { catalogApi } from '@/services/endpoints'
import type { CatalogItem } from '@/types/models'
import ItemSearch from './ItemSearch.vue'

const filter: CatalogItem = {
  type: 'produto',
  refId: 'p1',
  sku: 'FIL-0001',
  code: '789',
  description: 'Filtro de óleo',
  unitPriceCents: 3500,
  stockQty: 0,
}
const change: CatalogItem = { ...filter, type: 'servico', refId: 's1', sku: '', code: '', description: 'Troca de óleo' }

describe('ItemSearch', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it('busca ao digitar e adiciona o item escolhido com as setas', async () => {
    const search = vi.spyOn(catalogApi, 'search').mockResolvedValue([filter, change])
    const wrapper = mount(ItemSearch)
    const input = wrapper.find('input')
    await input.setValue('ol')
    await input.setValue('oleo')
    vi.advanceTimersByTime(250)
    await flushPromises()
    expect(search).toHaveBeenCalledExactlyOnceWith('oleo')
    expect(wrapper.text()).toContain('FIL-0001')

    // Dois resultados: o Enter sem escolha não adiciona nada.
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(wrapper.emitted('select')).toBeUndefined()

    await input.trigger('keydown', { key: 'ArrowUp' })
    await flushPromises()
    await input.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('select')).toEqual([[change]])
    expect(input.element.value).toBe('')
    expect(input.attributes('aria-expanded')).toBe('false')
  })

  it('adiciona pelo código lido antes de a busca automática rodar', async () => {
    const search = vi.spyOn(catalogApi, 'search').mockResolvedValue([filter, { ...filter, refId: 'p2', code: '7890' }])
    const wrapper = mount(ItemSearch)
    await wrapper.find('input').setValue('789')
    await wrapper.find('input').trigger('keydown', { key: 'Enter' })
    await flushPromises()
    vi.advanceTimersByTime(250)
    expect(search).toHaveBeenCalledTimes(1)
    expect(wrapper.emitted('select')).toEqual([[filter]])
  })

  it('ignora a resposta de uma busca antiga e mostra erros', async () => {
    let resolveOld: (items: CatalogItem[]) => void = () => {}
    vi.spyOn(catalogApi, 'search')
      .mockReturnValueOnce(new Promise((resolve) => (resolveOld = resolve)))
      .mockRejectedValueOnce(new Error('Sem conexão'))
    const wrapper = mount(ItemSearch)
    await wrapper.find('input').setValue('fil')
    vi.advanceTimersByTime(250)
    await wrapper.find('input').setValue('outro')
    resolveOld([filter])
    await flushPromises()
    expect(wrapper.findAll('[role="option"]')).toHaveLength(0)
    vi.advanceTimersByTime(250)
    await flushPromises()
    expect(wrapper.find('[role="alert"]').text()).toBe('Sem conexão')
  })
})
