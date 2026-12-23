import type { Dashboard } from '@/types/models'
import { formatMoney } from '@/utils/format'

export type Section = 'os' | 'financeiro' | 'cadastros'
export const SECTION_LABEL: Record<Section, string> = {
  os: 'Ordens de Serviço',
  financeiro: 'Financeiro',
  cadastros: 'Cadastros',
}

export interface Card {
  key: keyof Dashboard
  label: string
  section: Section
  money?: boolean
  alert?: (value: number) => boolean
  to: (today: string) => string
}

const orders = (query: string) => () => `/work-orders?${query}`
const to = (path: string) => () => path
const positive = (v: number) => v > 0

export const CARDS: Card[] = [
  { key: 'openWorkOrders', label: 'OS abertas', section: 'os', to: orders('status=aberto&type=servico') },
  {
    key: 'pendingBudgets',
    label: 'Orçamentos pendentes',
    section: 'os',
    to: orders('status=aberto&type=orcamento'),
  },
  { key: 'inProgressWorkOrders', label: 'Em andamento', section: 'os', to: orders('status=em_andamento') },
  { key: 'waitingPartsWorkOrders', label: 'Aguard. peça', section: 'os', to: orders('status=aguardando_peca') },
  { key: 'readyWorkOrders', label: 'Prontas', section: 'os', to: orders('status=pronto') },
  {
    key: 'deliveredTodayWorkOrders',
    label: 'Entregues hoje',
    section: 'os',
    to: (d) => `/work-orders?status=entregue&from=${d}&to=${d}`,
  },
  { key: 'cancelledWorkOrders', label: 'Canceladas', section: 'os', to: orders('status=cancelado') },
  { key: 'staleWorkOrders', label: 'Abertas há +7 dias', section: 'os', alert: positive, to: orders('stale=true') },
  { key: 'revenueDayCents', label: 'Faturamento hoje', section: 'financeiro', money: true, to: to('/cash') },
  { key: 'revenueWeekCents', label: 'Faturamento semana', section: 'financeiro', money: true, to: to('/cash') },
  { key: 'revenueMonthCents', label: 'Faturamento mês', section: 'financeiro', money: true, to: to('/cash') },
  { key: 'expensesMonthCents', label: 'Despesas mês', section: 'financeiro', money: true, to: to('/cash') },
  {
    key: 'averageTicketCents',
    label: 'Ticket médio',
    section: 'financeiro',
    money: true,
    to: orders('status=entregue'),
  },
  {
    key: 'receivableCents',
    label: 'A receber',
    section: 'financeiro',
    money: true,
    to: to('/receivables'),
  },
  {
    key: 'overdueCents',
    label: 'Em atraso',
    section: 'financeiro',
    money: true,
    alert: positive,
    to: to('/receivables?status=vencida'),
  },
  {
    key: 'cashBalanceCents',
    label: 'Saldo caixa',
    section: 'financeiro',
    money: true,
    alert: (v) => v < 0,
    to: to('/cash'),
  },
  { key: 'clientsToday', label: 'Clientes hoje', section: 'cadastros', to: (d) => `/work-orders?from=${d}&to=${d}` },
  { key: 'totalClients', label: 'Total clientes', section: 'cadastros', to: to('/clients') },
  { key: 'totalVehicles', label: 'Total veículos', section: 'cadastros', to: to('/vehicles') },
  { key: 'totalProducts', label: 'Total produtos', section: 'cadastros', to: to('/products') },
  {
    key: 'lowStockProducts',
    label: 'Estoque baixo',
    section: 'cadastros',
    alert: positive,
    to: to('/products?lowStock=true'),
  },
]

export const cardValue = (card: Card, data: Dashboard) =>
  card.money ? formatMoney(data[card.key] as number) : String(data[card.key])

export interface Layout {
  order: string[]
  hidden: string[]
}

/** Aplica a ordem salva; cartões novos vão para o fim. */
export function orderedCards(layout: Layout): Card[] {
  const position = (c: Card) => {
    const i = layout.order.indexOf(c.key)
    return i < 0 ? layout.order.length + CARDS.indexOf(c) : i
  }
  return [...CARDS].sort((a, b) => position(a) - position(b))
}

/** Move um cartão dentro da sua seção. */
export function moveCard(layout: Layout, key: string, step: -1 | 1): Layout {
  const all = orderedCards(layout)
  const card = all.find((c) => c.key === key)
  const peers = all.filter((c) => c.section === card?.section)
  const other = peers[peers.findIndex((c) => c.key === key) + step]
  if (!card || !other) return layout
  const order = all.map((c) => c.key as string)
  const [a, b] = [order.indexOf(card.key), order.indexOf(other.key)]
  ;[order[a], order[b]] = [order[b], order[a]]
  return { ...layout, order }
}
