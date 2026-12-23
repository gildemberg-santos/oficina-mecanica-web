import { defineStore } from 'pinia'
import { ref, shallowRef } from 'vue'
import { receivablesApi } from '@/services/endpoints'
import type { PaymentInput, Receivable } from '@/types/models'

export const useReceivableStore = defineStore('receivables', () => {
  const items = shallowRef<Receivable[]>([])
  const loading = ref(false)
  const error = ref('')
  let params: object = {}

  async function fetch(next: object = params) {
    params = { ...next }
    loading.value = true
    error.value = ''
    try {
      items.value = await receivablesApi.list(params)
    } catch (e) {
      error.value = (e as Error).message
    } finally {
      loading.value = false
    }
  }
  async function receive(id: string, body: PaymentInput) {
    await receivablesApi.receive(id, body)
    await fetch()
  }
  async function reschedule(id: string, dueDate: string) {
    await receivablesApi.reschedule(id, dueDate)
    await fetch()
  }
  return { items, loading, error, fetch, receive, reschedule }
})
