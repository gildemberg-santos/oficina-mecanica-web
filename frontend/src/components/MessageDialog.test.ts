import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { MessagePreview } from '@/types/models'
import MessageDialog from './MessageDialog.vue'

const render = (extra: Partial<MessagePreview>) =>
  mount(MessageDialog, {
    props: {
      busy: false,
      preview: {
        kind: 'orcamento',
        channel: 'link',
        to: '5585999990000',
        text: 'Olá, Ana!',
        updatedAt: 'v1',
        ...extra,
      },
    },
  })

describe('MessageDialog', () => {
  it('mostra o texto e abre o link em outra aba, sem acesso à página', async () => {
    const wrapper = render({ url: 'https://wa.me/5585999990000?text=Ol%C3%A1' })
    expect(wrapper.get('[data-testid="message-text"]').text()).toBe('Olá, Ana!')
    const link = wrapper.get('a')
    expect(link.attributes()).toMatchObject({ target: '_blank', rel: 'noopener noreferrer' })
    expect(link.attributes('href')).toContain('wa.me/5585999990000')
    await link.trigger('click')
    expect(wrapper.emitted('send')).toHaveLength(1)
  })

  it('no envio automático usa um botão, bloqueado durante o envio', async () => {
    const wrapper = render({ channel: 'automatico' })
    expect(wrapper.find('a').exists()).toBe(false)
    const button = wrapper.get('.btn-primary')
    await button.trigger('click')
    expect(wrapper.emitted('send')).toHaveLength(1)
    await wrapper.setProps({ busy: true })
    expect(button.attributes('disabled')).toBeDefined()
  })
})
