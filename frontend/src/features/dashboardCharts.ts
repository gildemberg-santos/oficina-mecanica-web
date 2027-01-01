import type { BarItem } from '@/components/BarList.vue'
import { CARDS } from '@/features/dashboardCards'
import type { Dashboard, DashboardCharts } from '@/types/models'
import { formatMoney } from '@/utils/format'

export type ChartKey = 'chartWorkshop' | 'chartReceivables' | 'chartMonths' | 'chartMix'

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
  { key: 'chartMonths', label: 'Faturamento e despesas por mês', ownerOnly: true, replaces: [] },
  { key: 'chartMix', label: 'Peças e serviços nas OS entregues no mês', ownerOnly: true, replaces: [] },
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

// Meio-dia evita que o fuso do navegador mude o dia ou o mês.
const noon = (date: string) => new Date(`${date}T12:00:00`)
const monthName = (date: string, month: 'short' | 'long') =>
  new Intl.DateTimeFormat('pt-BR', { month }).format(noon(date)).replace('.', '')

export function monthColumns({ months }: DashboardCharts) {
  return months.map((m) => {
    const name = monthName(`${m.month}-01`, 'short')
    return {
      name,
      values: [m.revenueCents, m.expensesCents],
      text: `${name}/${m.month.slice(0, 4)}: ${formatMoney(m.revenueCents)} faturados, ${formatMoney(m.expensesCents)} em despesas`,
    }
  })
}

/** Variação sobre o mesmo período do mês anterior; sem base de comparação, não há o que dizer. */
export function revenueChange(current: number, { previousPeriod: p }: DashboardCharts) {
  if (p.revenueCents <= 0) return null
  const percent = Math.round(((current - p.revenueCents) / p.revenueCents) * 100)
  const arrow = percent > 0 ? '↑' : percent < 0 ? '↓' : '→'
  const days = `1 a ${Number(p.to.slice(8))} de ${monthName(p.to, 'long')}`
  return { percent, text: `${arrow} ${Math.abs(percent)}% sobre ${days}` }
}

export function mixParts({ deliveredMix: m }: DashboardCharts) {
  const total = m.partsCents + m.servicesCents
  const part = (label: string, value: number, color: string) => ({
    label,
    value,
    color,
    percent: total ? Math.round((value / total) * 100) : 0,
  })
  return [part('Peças', m.partsCents, 'var(--link)'), part('Serviços', m.servicesCents, 'var(--color-warning)')]
}
