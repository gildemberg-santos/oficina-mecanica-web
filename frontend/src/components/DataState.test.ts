import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import DataState from './DataState.vue'

const render = (props: Partial<{ loading: boolean; error: string; empty: boolean }>) =>
  mount(DataState, {
    props: { loading: false, error: '', empty: false, emptyText: 'Nada aqui.', ...props },
    slots: { default: '<ul>lista</ul>' },
  })

it('mostra carregando, erro e vazio no lugar da lista', () => {
  expect(render({ loading: true, empty: true }).get('[role="status"]').text()).toBe('Carregando...')
  expect(render({ error: 'Sem conexão' }).get('[role="alert"]').text()).toBe('Sem conexão')
  const empty = render({ empty: true })
  expect(empty.text()).toBe('Nada aqui.')
  expect(empty.find('ul').exists()).toBe(false)
})

it('mantém a lista na tela, sem interação, enquanto atualiza', () => {
  const wrapper = render({ loading: true })
  expect(wrapper.find('ul').exists()).toBe(true)
  expect(wrapper.attributes('aria-busy')).toBe('true')
  expect(wrapper.attributes()).toHaveProperty('inert')
  expect(render({}).attributes()).not.toHaveProperty('inert')
})
