import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it, vi } from 'vitest'
import { authApi } from '@/services/endpoints'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/useUiStore'
import type { Account, Company } from '@/types/models'
import { toLogo } from '@/utils/image'
import CompanyLogo from './CompanyLogo.vue'

vi.mock('@/utils/image', () => ({ toLogo: vi.fn() }))

const company = (logoId: string) => ({ id: 'c', name: 'Oficina', logoId }) as Company

beforeEach(() => {
  setActivePinia(createPinia())
  useAuthStore().user = { role: 'owner', company: company('') } as Account
})

async function choose(wrapper: ReturnType<typeof mount>) {
  const input = wrapper.find('input')
  Object.defineProperty(input.element, 'files', { value: [new File(['x'], 'logo.jpg')], configurable: true })
  await input.trigger('change')
  await flushPromises()
}

it('envia a imagem convertida, mostra e remove', async () => {
  const png = new Blob(['png'])
  vi.mocked(toLogo).mockResolvedValue(png)
  const set = vi.spyOn(authApi, 'setLogo').mockResolvedValue(company('l1'))
  const remove = vi.spyOn(authApi, 'removeLogo').mockResolvedValue(company(''))
  const wrapper = mount(CompanyLogo)
  expect(wrapper.find('img').exists()).toBe(false)

  await choose(wrapper)
  expect(set).toHaveBeenCalledWith(png)
  expect(wrapper.find('img').attributes('src')).toContain('/company/logo?v=l1')

  vi.spyOn(useUiStore(), 'confirm').mockResolvedValue(true)
  await wrapper
    .findAll('button')
    .find((b) => b.text() === 'Remover')!
    .trigger('click')
  await flushPromises()
  expect(remove).toHaveBeenCalled()
  expect(wrapper.find('img').exists()).toBe(false)
})

it('avisa quando a imagem não serve', async () => {
  vi.mocked(toLogo).mockRejectedValue(new Error('Não foi possível ler a imagem.'))
  const notify = vi.spyOn(useUiStore(), 'notify')
  await choose(mount(CompanyLogo))
  expect(notify).toHaveBeenCalledWith('Não foi possível ler a imagem.', true)
})
