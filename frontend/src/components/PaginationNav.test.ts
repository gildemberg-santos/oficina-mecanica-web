import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import PaginationNav from './PaginationNav.vue'

it('navega e trava nas pontas', async () => {
  const wrapper = mount(PaginationNav, { props: { page: 1, total: 41, loading: false } })
  const [previous, next] = wrapper.findAll('button')
  expect(wrapper.text()).toContain('Página 1 de 3 · 41 registros')
  expect(previous.attributes('disabled')).toBeDefined()
  await next.trigger('click')
  expect(wrapper.emitted('go')).toEqual([[2]])
  await wrapper.setProps({ page: 3 })
  expect(next.attributes('disabled')).toBeDefined()
})

it('some quando tudo cabe em uma página', () => {
  const wrapper = mount(PaginationNav, { props: { page: 1, total: 20, loading: false } })
  expect(wrapper.find('nav').exists()).toBe(false)
})
