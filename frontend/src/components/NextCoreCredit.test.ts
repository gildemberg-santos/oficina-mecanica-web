import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import NextCoreCredit from './NextCoreCredit.vue'

it('credita a NextCore com link para o site em outra aba', () => {
  const link = mount(NextCoreCredit).get('a')
  expect(link.text()).toBe('Desenvolvido por NextCore')
  expect(link.attributes()).toMatchObject({ href: 'https://nextcore.dev.br', target: '_blank', rel: 'noopener' })
})
