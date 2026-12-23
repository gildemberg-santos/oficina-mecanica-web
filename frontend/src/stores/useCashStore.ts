import { defineStore } from 'pinia'
import { ref, shallowRef } from 'vue'
import { cashApi } from '@/services/endpoints'
import type { CashDetail, MovementInput, PaymentMethod, WorkOrder } from '@/types/models'
import { PAGE_SIZE, pagedList } from './pagedList'

export const useCashStore = defineStore('cash', () => {
  const current = shallowRef<CashDetail | null>(null)
  const selected = shallowRef<CashDetail | null>(null)
  const pending = shallowRef<WorkOrder[]>([])
  const loading = ref(true)
  const error = ref('')
  const history = pagedList(cashApi.closed)
  async function goToClosed(page: number) {
    await history.goTo(page)
    error.value = history.error.value
  }

  async function load() {
    loading.value = true
    error.value = ''
    try {
      const [register] = await Promise.all([
        cashApi.current(),
        history.fetch({ page: history.page.value, pageSize: PAGE_SIZE }),
      ])
      current.value = register
      error.value = history.error.value
    } catch (e) {
      error.value = (e as Error).message
    } finally {
      loading.value = false
    }
  }
  // Toda mutação recarrega do servidor, que é quem calcula os saldos.
  async function mutate(fn: () => Promise<unknown>) {
    try {
      await fn()
    } finally {
      await load()
    }
  }
  const open = (cents: number) => mutate(() => cashApi.open(cents))
  const close = (id: string, countedCents: number) => mutate(() => cashApi.close(id, countedCents))
  const remove = (id: string) => mutate(() => cashApi.remove(id))
  const saveMovement = (registerId: string, id: string | null, body: MovementInput) =>
    mutate(() => (id ? cashApi.updateMovement(id, body) : cashApi.addMovement(registerId, body)))
  const removeMovement = (id: string) => mutate(() => cashApi.removeMovement(id))
  const loadPending = async () => void (pending.value = await cashApi.pendingOrders())
  const launch = (registerId: string, ids: string[], method: PaymentMethod) =>
    mutate(() => cashApi.launchOrders(registerId, ids, method))
  const select = async (id: string) => void (selected.value = await cashApi.detail(id))

  return {
    current,
    closed: history.items,
    closedMeta: history.meta,
    closedPage: history.page,
    closedLoading: history.loading,
    goToClosed,
    selected,
    pending,
    loading,
    error,
    load,
    open,
    close,
    remove,
    saveMovement,
    removeMovement,
    loadPending,
    launch,
    select,
  }
})
