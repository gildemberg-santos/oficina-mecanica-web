import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { useAuthStore } from '@/stores/auth'
import type { Account } from '@/types/models'
import HelpPopover from './HelpPopover.vue'
import ModalDialog from './ModalDialog.vue'

const popover = () => document.querySelector<HTMLElement>('.help-popover')
const press = (target: Element, key: string, init: KeyboardEventInit = {}) => {
  target.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...init }))
  return flushPromises()
}

async function open(topic: 'os.cancel' | 'cash.open' = 'cash.open') {
  const wrapper = mount(HelpPopover, { attachTo: document.body, props: { topic } })
  await wrapper.get('button').trigger('click')
  await flushPromises()
  return wrapper
}

describe('HelpPopover', () => {
  beforeEach(() => setActivePinia(createPinia()))
  afterEach(() => (document.body.innerHTML = ''))

  it('abre com clique, descreve o assunto e leva o foco para a explicação', async () => {
    const wrapper = await open()
    const button = wrapper.get('button')
    expect(button.attributes()).toMatchObject({ 'aria-label': 'Ajuda', title: 'Abrir o caixa', type: 'button' })
    expect(button.attributes('aria-expanded')).toBe('true')
    const panel = popover()!
    expect(panel.getAttribute('role')).toBe('dialog')
    expect(document.getElementById(panel.getAttribute('aria-labelledby')!)?.textContent).toBe('Abrir o caixa')
    expect(panel.textContent).toContain('Saldo inicial')
    expect(document.activeElement).toBe(panel)
    wrapper.unmount()
  })

  it('fecha com Esc, com toque fora e com o botão de fechar, devolvendo o foco', async () => {
    const wrapper = await open()
    const button = wrapper.get('button').element as HTMLButtonElement
    const closings = [
      () => press(popover()!, 'Escape'),
      () => press(button, 'Escape'),
      () => {
        document.querySelector<HTMLElement>('[data-testid="help-backdrop"]')!.click()
        return flushPromises()
      },
      () => {
        document.querySelector<HTMLElement>('[aria-label="Fechar ajuda"]')!.click()
        return flushPromises()
      },
      () => {
        button.click()
        return flushPromises()
      },
    ]
    for (const close of closings) {
      if (!popover()) {
        button.click()
        await flushPromises()
      }
      await close()
      expect(popover()).toBeNull()
      expect(document.activeElement).toBe(button)
      expect(button.getAttribute('aria-expanded')).toBe('false')
    }
    wrapper.unmount()
  })

  it('fecha quando o Tab sai pelas pontas', async () => {
    const wrapper = await open()
    await press(popover()!, 'Tab')
    expect(popover()).not.toBeNull()
    await press(document.querySelector('[aria-label="Fechar ajuda"]')!, 'Tab')
    expect(popover()).toBeNull()

    await wrapper.get('button').trigger('click')
    await flushPromises()
    await press(popover()!, 'Tab', { shiftKey: true })
    expect(popover()).toBeNull()
    wrapper.unmount()
  })

  it('dentro de um diálogo, fica nele e o Esc fecha só a ajuda', async () => {
    const wrapper = mount(ModalDialog, {
      attachTo: document.body,
      props: { title: 'Fechar caixa', help: 'cash.close' },
      slots: { default: '<input name="counted" />' },
    })
    expect(document.activeElement).toBe(wrapper.get('[name="counted"]').element)
    await wrapper.get('.help-button').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="dialog"]').element.contains(popover())).toBe(true)
    await press(popover()!, 'Escape')
    expect(popover()).toBeNull()
    expect(wrapper.emitted('close')).toBeUndefined()
    wrapper.unmount()
  })

  it('mostra a cada perfil só o que ele pode fazer', async () => {
    const auth = useAuthStore()
    auth.user = { role: 'operator' } as Account
    let wrapper = await open('os.cancel')
    expect(popover()!.textContent).not.toContain('Excluir')
    wrapper.unmount()

    auth.user = { role: 'owner' } as Account
    wrapper = await open('os.cancel')
    expect(popover()!.textContent).toContain('"Excluir"')
    wrapper.unmount()
  })
})
