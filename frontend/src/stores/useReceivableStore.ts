import { defineStore } from 'pinia'
import { receivablesApi } from '@/services/endpoints'
import type { PaymentInput } from '@/types/models'
import { pagedList } from './pagedList'

export const useReceivableStore = defineStore('receivables', () => {
  const list = pagedList(receivablesApi.list)

  async function receive(id: string, body: PaymentInput) {
    await receivablesApi.receive(id, body)
    await list.fetch()
  }
  async function reschedule(id: string, dueDate: string) {
    await receivablesApi.reschedule(id, dueDate)
    await list.fetch()
  }
  return { ...list, receive, reschedule }
})
