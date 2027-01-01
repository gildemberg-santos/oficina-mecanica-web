import { ref, watch } from 'vue'
import { HIDDEN_BY_DEFAULT, type Layout } from '@/features/dashboardCards'

const KEY = 'om_dashboard_layout'

function stored(): Layout {
  try {
    const v = JSON.parse(localStorage.getItem(KEY) ?? '')
    if (Array.isArray(v.order) && Array.isArray(v.hidden)) return v
  } catch {
    // sem configuração salva
  }
  return { order: [], hidden: [...HIDDEN_BY_DEFAULT] }
}

/** Preferência por navegador, como no app, que guardava no próprio aparelho. */
export function useDashboardLayout() {
  const layout = ref<Layout>(stored())
  watch(layout, (v) => localStorage.setItem(KEY, JSON.stringify(v)), { deep: true })
  return layout
}
