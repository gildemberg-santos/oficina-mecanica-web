import type { BarItem } from '@/components/BarList.vue'
import { CARDS } from '@/features/dashboardCards'
import type { Dashboard, DashboardCharts } from '@/types/models'
import { formatMoney } from '@/utils/format'

export type ChartKey = 'chartWorkshop' | 'chartReceivables'

/** Cada gráfico, e os cartões que ele substitui enquanto está na tela. */
export const CHARTS: { key: ChartKey; label: string; ownerOnly: boolean; replaces: (keyof Dashboard)[] }[] = [
  {
    key: 'chartWorkshop',
    label: 'Ordens de serviço no pátio',
    ownerOnly: false,
    // Na ordem do fluxo.
    replaces: ['pendingBudgets', 'openWorkOrders', 'inProgressWorkOrders', 'waitingPartsWorkOrders', 'readyWorkOrders'],
  },
  {
    key: 'chartReceivables',
    label: 'A receber por vencimento',
    ownerOnly: true,
    replaces: ['receivableCents', 'overdueCents'],
  },
]

/** Os números e os links são os mesmos dos cartões. */
export function workshopBars(summary: Dashboard): BarItem[] {
  return CHARTS[0].replaces.map((key) => {
    const card = CARDS.find((c) => c.key === key)!
    const value = summary[key] as number
    return { label: card.label, value, text: String(value), to: card.to(summary.today) }
  })
}

export function receivableBars({ receivablesByDue: r }: DashboardCharts): BarItem[] {
  const bar = (label: string, value: number) => ({ label, value, text: formatMoney(value) })
  return [
    { ...bar('Em atraso', r.overdueCents), danger: r.overdueCents > 0, to: '/receivables?status=vencida' },
    bar('Próximos 7 dias', r.next7DaysCents),
    bar('De 8 a 30 dias', r.days8To30Cents),
    bar('Depois de 30 dias', r.after30DaysCents),
  ]
}
