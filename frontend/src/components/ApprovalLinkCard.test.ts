import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ApprovalLinkCard from './ApprovalLinkCard.vue'

const link = { createdAt: '2026-12-30T12:00:00Z', orderUpdatedAt: 'v1' }
const render = (props: object) => mount(ApprovalLinkCard, { props: { version: 'v1', url: '', busy: false, ...props } })
const button = (wrapper: ReturnType<typeof render>, text: string) =>
  wrapper.findAll('button').find((b) => b.text() === text)

describe('ApprovalLinkCard', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('gera, mostra e copia o link', async () => {
    const wrapper = render({})
    await button(wrapper, 'Gerar link')!.trigger('click')
    expect(wrapper.emitted('create')).toHaveLength(1)
    expect(button(wrapper, 'Cancelar link')).toBeUndefined()

    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    await wrapper.setProps({ link, url: 'https://oficina.example/orcamento#abc' })
    expect(wrapper.get('input').element.value).toBe('https://oficina.example/orcamento#abc')
    await button(wrapper, 'Copiar link')!.trigger('click')
    expect(writeText).toHaveBeenCalledWith('https://oficina.example/orcamento#abc')
    vi.unstubAllGlobals()
  })

  it('avisa que o link caiu quando o orçamento muda e não oferece o antigo', async () => {
    const wrapper = render({ link, version: 'v2', url: 'https://oficina.example/orcamento#abc' })
    expect(wrapper.get('[role="alert"]').text()).toContain('não vale mais')
    expect(wrapper.find('input').exists()).toBe(false)
    expect(button(wrapper, 'Gerar outro link')).toBeDefined()
    await button(wrapper, 'Cancelar link')!.trigger('click')
    expect(wrapper.emitted('revoke')).toHaveLength(1)
  })
})
