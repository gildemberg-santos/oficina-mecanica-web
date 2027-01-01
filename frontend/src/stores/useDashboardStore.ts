import { defineStore } from 'pinia'
import { ref, shallowRef } from 'vue'
import { auditApi, dashboardApi } from '@/services/endpoints'
import type { AuditLog, Dashboard, DashboardCharts } from '@/types/models'

export const useDashboardStore = defineStore('dashboard', () => {
  const summary = shallowRef<Dashboard | null>(null)
  const audit = shallowRef<AuditLog[]>([])
  const error = ref('')
  const charts = shallowRef<DashboardCharts | null>(null)
  const chartsError = ref('')

  /** Separado do resumo: uma falha aqui não pode esconder os cartões. */
  async function loadCharts() {
    // Limpa antes: os dados podem ser de outra empresa, acessada antes nesta aba.
    charts.value = null
    chartsError.value = ''
    try {
      charts.value = await dashboardApi.charts()
    } catch (e) {
      chartsError.value = (e as Error).message
    }
  }

  async function load() {
    error.value = ''
    try {
      summary.value = await dashboardApi.summary()
    } catch (e) {
      error.value = (e as Error).message
    }
  }
  const loadAudit = async () => void (audit.value = await auditApi.list())
  return { summary, audit, error, load, loadAudit, charts, chartsError, loadCharts }
})
