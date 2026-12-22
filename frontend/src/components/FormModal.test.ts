import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { describe, expect, it, vi } from 'vitest'
import { serviceSchema } from '@/features/schemas'
import FormModal from './FormModal.vue'

const fields = [
  { key: 'description', label: 'Descrição' },
  { key: 'priceCents', label: 'Valor' },
]

describe('FormModal', () => {
  it('mostra erros e só envia dados válidos, já em centavos', async () => {
    const submit = vi.fn().mockResolvedValue(undefined)
    const wrapper = mount(FormModal, {
      props: { title: 'Serviço', fields, schema: serviceSchema, initial: { description: '', priceCents: '' }, submit },
      global: { plugins: [createPinia()] },
    })
    await wrapper.find('form').trigger('submit')
    expect(wrapper.text()).toContain('Descrição é obrigatória')
    expect(submit).not.toHaveBeenCalled()

    await wrapper.find('input[name="description"]').setValue('Revisão')
    await wrapper.find('input[name="priceCents"]').setValue('150,75')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(submit).toHaveBeenCalledWith({ description: 'Revisão', priceCents: 15075 })
    expect(wrapper.emitted('close')).toBeTruthy()
  })
})
