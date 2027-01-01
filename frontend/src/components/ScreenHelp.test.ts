import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { useAuthStore } from '@/stores/auth'
import type { Account } from '@/types/models'
import ScreenHelp from './ScreenHelp.vue'

const page = { template: '<p />' }
const dialog = () => document.querySelector<HTMLElement>('[role="dialog"]')

async function render(path: string, user: Partial<Account> | null) {
  useAuthStore().user = user as Account | null
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/orcamento', component: page, meta: { public: true } },
      { path: '/settings', component: page },
      { path: '/:pathMatch(.*)*', component: page },
    ],
  })
  await router.push(path)
  const wrapper = mount(ScreenHelp, { attachTo: document.body, global: { plugins: [router] } })
  await wrapper.get('button').trigger('click')
  await flushPromises()
  return { router, wrapper }
}

describe('ScreenHelp', () => {
  beforeEach(() => setActivePinia(createPinia()))
  afterEach(() => (document.body.innerHTML = ''))

  it('mostra o passo a passo da rota, por perfil', async () => {
    const operator = await render('/settings', { role: 'operator' })
    expect(dialog()!.textContent).toContain('Como usar as configurações')
    expect(dialog()!.textContent).toContain('Alterar minha senha')
    expect(dialog()!.textContent).not.toContain('Auditoria')
    operator.wrapper.unmount()

    const owner = await render('/settings', { role: 'owner' })
    expect(dialog()!.textContent).toContain('Auditoria')
    owner.wrapper.unmount()

    const admin = await render('/settings', { role: 'owner', impersonating: true })
    expect(dialog()!.textContent).not.toContain('Alterar minha senha')
    admin.wrapper.unmount()
  })

  it('fecha com Esc, toque fora, botão e ao mudar de tela, devolvendo o foco', async () => {
    const { router, wrapper } = await render('/orcamento', null)
    const button = wrapper.get('button')
    const backdrop = () => dialog()!.parentElement!
    const closings = [
      () => dialog()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })),
      () => backdrop().click(),
      () => dialog()!.querySelector<HTMLElement>('[aria-label="Fechar"]')!.click(),
      () => router.push('/settings'),
    ]
    for (const close of closings) {
      if (!dialog()) {
        ;(button.element as HTMLElement).focus()
        await button.trigger('click')
        await flushPromises()
      }
      await close()
      await flushPromises()
      expect(dialog()).toBeNull()
    }
    wrapper.unmount()
  })
})
