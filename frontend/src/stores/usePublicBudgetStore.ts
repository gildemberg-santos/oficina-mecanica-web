import { defineStore } from 'pinia'
import { ref, shallowRef } from 'vue'
import { publicBudgetApi } from '@/services/endpoints'
import type { PublicBudget } from '@/types/models'

/** O orçamento aberto pelo cliente, pelo link. */
export const usePublicBudgetStore = defineStore('publicBudget', () => {
  const budget = shallowRef<PublicBudget | null>(null)
  const loading = ref(false)
  const error = ref('')

  async function open(token: string) {
    budget.value = null
    loading.value = true
    error.value = ''
    try {
      budget.value = await publicBudgetApi.get(token)
    } catch (e) {
      error.value = (e as Error).message
    } finally {
      loading.value = false
    }
  }
  const version = () => budget.value?.updatedAt ?? ''
  async function approve(token: string, approvedItems: number[], note: string) {
    budget.value = await publicBudgetApi.approve(token, { approvedItems, note, updatedAt: version() })
  }
  async function refuse(token: string, note: string) {
    budget.value = await publicBudgetApi.refuse(token, { note, updatedAt: version() })
  }
  return { budget, loading, error, open, approve, refuse }
})
