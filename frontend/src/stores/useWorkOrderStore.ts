import { defineStore } from 'pinia'
import { ref, shallowRef } from 'vue'
import { workOrdersApi } from '@/services/endpoints'
import type {
  ApprovalInput,
  PaymentInput,
  SettlementInput,
  WorkOrder,
  WorkOrderInput,
  WorkOrderStatus,
} from '@/types/models'

export const useWorkOrderStore = defineStore('workOrders', () => {
  const items = shallowRef<WorkOrder[]>([])
  const current = shallowRef<WorkOrder | null>(null)
  const loading = ref(false)
  const error = ref('')

  async function run(fn: () => Promise<void>) {
    loading.value = true
    error.value = ''
    try {
      await fn()
    } catch (e) {
      error.value = (e as Error).message
    } finally {
      loading.value = false
    }
  }
  const fetch = (params: object) => run(async () => void (items.value = await workOrdersApi.list(params)))
  const open = (id: string) => {
    current.value = null
    return run(async () => void (current.value = await workOrdersApi.get(id)))
  }
  async function save(id: string | null, body: WorkOrderInput) {
    current.value = id ? await workOrdersApi.update(id, body) : await workOrdersApi.create(body)
    return current.value
  }
  async function changeStatus(id: string, status: WorkOrderStatus, settlement?: SettlementInput) {
    current.value = await workOrdersApi.changeStatus(id, status, settlement)
  }
  async function pay(id: string, body: PaymentInput) {
    current.value = await workOrdersApi.pay(id, body)
  }
  async function refund(id: string, body: PaymentInput) {
    current.value = await workOrdersApi.refund(id, body)
  }
  async function approve(id: string, body: ApprovalInput) {
    current.value = await workOrdersApi.approve(id, body)
  }
  async function refuse(id: string, note: string) {
    current.value = await workOrdersApi.refuse(id, note)
  }
  const remove = (id: string) => workOrdersApi.remove(id)
  return { items, current, loading, error, fetch, open, save, changeStatus, pay, refund, approve, refuse, remove }
})
