import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { expect, it, vi } from 'vitest'
import { workOrdersApi } from '@/services/endpoints'
import type { WorkOrder } from '@/types/models'
import WorkOrderListView from './WorkOrderListView.vue'

const order = { id: 'o1', number: 7, clientName: 'Fulano', vehiclePlate: 'ABC1D23', status: 'pronto', type: 'servico' }

it('avisa no botão quantos filtros vieram da URL e nomeia as células para o celular', async () => {
  vi.spyOn(workOrdersApi, 'list').mockResolvedValue({
    items: [{ ...order, openedAt: '2026-12-01T12:00:00Z', totalCents: 1000 } as WorkOrder],
    meta: { total: 1 },
  })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:any(.*)*', component: WorkOrderListView }],
  })
  await router.push('/work-orders?status=pronto&type=servico')
  const wrapper = mount(WorkOrderListView, { global: { plugins: [router, createPinia()] } })
  await flushPromises()

  const toggle = wrapper.get('[aria-controls="order-filters"]')
  expect(toggle.text()).toBe('Filtros (2)')
  expect(wrapper.get('#order-filters').classes()).toContain('hidden')
  await toggle.trigger('click')
  expect(wrapper.get('#order-filters').classes()).not.toContain('hidden')
  expect(wrapper.get('[data-label="Veículo"]').text()).toBe('ABC-1D23')
})
