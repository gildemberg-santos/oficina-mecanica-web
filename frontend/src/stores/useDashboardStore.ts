import { defineStore } from 'pinia'
import { ref, shallowRef } from 'vue'
import { auditApi, dashboardApi } from '@/services/endpoints'
import type { AuditLog, Dashboard } from '@/types/models'

export const useDashboardStore = defineStore('dashboard', () => {
  const summary = shallowRef<Dashboard | null>(null)
  const audit = shallowRef<AuditLog[]>([])
  const error = ref('')

  async function load() {
    error.value = ''
    try {
      summary.value = await dashboardApi.summary()
    } catch (e) {
      error.value = (e as Error).message
    }
  }
  const loadAudit = async () => void (audit.value = await auditApi.list())
  return { summary, audit, error, load, loadAudit }
})
