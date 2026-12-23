import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { authApi } from '@/services/endpoints'
import { useAuthStore } from '@/stores/auth'
import type { Account } from '@/types/models'
import SettingsView from './SettingsView.vue'

describe('Alterar minha senha', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('fica disponível ao administrador e só envia senha válida e confirmada', async () => {
    const change = vi.spyOn(authApi, 'changePassword').mockResolvedValue(undefined)
    useAuthStore().user = { name: 'Admin', email: 'a@example.com', role: 'platform_admin', company: null } as Account
    const wrapper = mount(SettingsView, { global: { stubs: { teleport: true } } })
    await wrapper
      .findAll('button')
      .find((b) => b.text() === 'Alterar minha senha')!
      .trigger('click')

    const fill = async (current: string, next: string, confirmation: string) => {
      await wrapper.find('[name="currentPassword"]').setValue(current)
      await wrapper.find('[name="newPassword"]').setValue(next)
      await wrapper.find('[name="confirmation"]').setValue(confirmation)
      await wrapper.find('form').trigger('submit')
      await flushPromises()
    }
    await fill('atual', 'onze-letras', 'onze-letras')
    expect(wrapper.text()).toContain('ao menos 12 caracteres')
    await fill('atual', 'senha-bem-longa', 'senha-diferente')
    expect(wrapper.text()).toContain('As senhas não conferem')
    expect(change).not.toHaveBeenCalled()

    await fill('atual', 'senha-bem-longa', 'senha-bem-longa')
    expect(change).toHaveBeenCalledWith({ currentPassword: 'atual', newPassword: 'senha-bem-longa' })
    expect(wrapper.find('form').exists()).toBe(false)
  })
})
