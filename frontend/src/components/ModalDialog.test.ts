import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import ModalDialog from './ModalDialog.vue'

it('foca o primeiro campo do conteúdo e fecha com Esc', async () => {
  const wrapper = mount(ModalDialog, {
    attachTo: document.body,
    props: { title: 'Título' },
    slots: { default: '<input name="first" /><button>Salvar</button>' },
  })
  expect(document.activeElement).toBe(wrapper.get('[name="first"]').element)
  await wrapper.get('[role="dialog"]').trigger('keydown', { key: 'Escape' })
  expect(wrapper.emitted('close')).toHaveLength(1)
  wrapper.unmount()
})

it('foca o botão de fechar quando o conteúdo não tem campos', () => {
  const wrapper = mount(ModalDialog, { attachTo: document.body, props: { title: 'Título' } })
  expect(document.activeElement).toBe(wrapper.get('[aria-label="Fechar"]').element)
  wrapper.unmount()
})
