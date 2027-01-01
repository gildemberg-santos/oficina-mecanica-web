import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { beforeEach, expect, it, vi } from 'vitest'
import { useAuthStore } from '@/stores/auth'
import type { Account } from '@/types/models'
import AppShell from './AppShell.vue'

const page = { template: '<p>página</p>' }

async function render(role: string) {
  useAuthStore().user = { name: 'Fulano', role } as Account
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:any(.*)*', component: page }] })
  await router.push('/cash')
  return { router, wrapper: mount(AppShell, { attachTo: document.body, global: { plugins: [router] } }) }
}
const texts = (links: { text: () => string }[]) => links.map((l) => l.text())

beforeEach(() => setActivePinia(createPinia()))

it('mostra os atalhos do celular e marca a tela atual', async () => {
  const { wrapper } = await render('owner')
  const tabs = wrapper.findAll('nav[aria-label="Atalhos"] a')
  expect(texts(tabs)).toEqual(['Início', 'OS', 'Caixa', 'A receber'])
  expect(tabs[2].classes()).toContain('tab-active')
  expect(wrapper.findAll('nav[aria-label="Principal"] a')).toHaveLength(10)
  wrapper.unmount()
})

it('mostra ao administrador da plataforma só empresas e configurações', async () => {
  const { wrapper } = await render('platform_admin')
  expect(texts(wrapper.findAll('nav[aria-label="Principal"] a'))).toEqual(['Empresas', 'Configurações'])
  wrapper.unmount()
})

it('abre o menu, fecha com Esc devolvendo o foco e fecha ao navegar', async () => {
  const { router, wrapper } = await render('owner')
  const button = wrapper.get('nav[aria-label="Atalhos"] button')
  const menu = wrapper.get('aside')
  await button.trigger('click')
  await nextTick()
  expect(menu.attributes('role')).toBe('dialog')
  expect(menu.element.contains(document.activeElement)).toBe(true)

  await menu.trigger('keydown', { key: 'Escape' })
  expect(menu.classes()).toContain('hidden')
  expect(document.activeElement).toBe(button.element)

  await button.trigger('click')
  await router.push('/clients')
  await nextTick()
  expect(menu.classes()).toContain('hidden')
  wrapper.unmount()
})

it('avisa o administrador dentro de uma empresa e o leva de volta', async () => {
  const { wrapper } = await render('owner')
  const auth = useAuthStore()
  expect(wrapper.find('[role="status"]').exists()).toBe(false)
  auth.user = { ...auth.user!, impersonating: true, company: { name: 'Oficina A' } } as Account
  await nextTick()
  const banner = wrapper.get('[role="status"]')
  expect(banner.text()).toContain('Oficina A')
  const leave = vi.spyOn(auth, 'leaveCompany').mockResolvedValue()
  const assign = vi.fn()
  vi.stubGlobal('location', { ...window.location, assign })
  await banner.get('button').trigger('click')
  await flushPromises()
  expect(leave).toHaveBeenCalled()
  expect(assign).toHaveBeenCalledWith('/companies')
  vi.unstubAllGlobals()
  wrapper.unmount()
})

it('esconde do menu o que o administrador desligou', async () => {
  const { wrapper } = await render('owner')
  const menu = () => texts(wrapper.findAll('nav[aria-label="Principal"] a'))
  expect(menu()).toContain('Contas a receber')
  useAuthStore().user = { name: 'Fulano', role: 'owner', features: { receivables: false } } as unknown as Account
  await nextTick()
  expect(menu()).not.toContain('Contas a receber')
  wrapper.unmount()
})
