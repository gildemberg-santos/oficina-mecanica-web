import type { IconName } from '@/components/icons'
import type { Dashboard } from '@/types/models'
import { formatMoney } from '@/utils/format'

export type Section = 'action' | 'main' | 'other'
export const SECTION_LABEL: Record<Section, string> = {
  action: 'Precisa de atenção',
  main: 'Números principais',
  other: 'Outros indicadores',
}

export interface Card {
  key: keyof Dashboard
  label: string
  section: Section
  icon: IconName
  money?: boolean
  ownerOnly?: boolean
  alert?: (value: number) => boolean
  to: (today: string) => string
}

const orders = (query: string) => () => `/work-orders?${query}`
const to = (path: string) => () => path
const positive = (v: number) => v > 0

export const CARDS: Card[] = [
  {
    key: 'staleWorkOrders',
    icon: 'clock',
    label: 'Abertas há +7 dias',
    section: 'action',
    alert: positive,
    to: orders('stale=true'),
  },
  {
    key: 'lowStockProducts',
    icon: 'alert',
    label: 'Estoque baixo',
    section: 'action',
    alert: positive,
    to: to('/products?lowStock=true'),
  },
  {
    key: 'deliveredTodayWorkOrders',
    icon: 'car',
    label: 'Entregues hoje',
    section: 'action',
    to: (d) => `/work-orders?status=entregue&from=${d}&to=${d}`,
  },
  {
    key: 'clientsToday',
    icon: 'users',
    label: 'Clientes hoje',
    section: 'action',
    to: (d) => `/work-orders?from=${d}&to=${d}`,
  },
  {
    key: 'revenueMonthCents',
    icon: 'up',
    label: 'Faturamento mês',
    section: 'main',
    money: true,
    to: to('/cash'),
  },
  {
    key: 'resultMonthCents',
    icon: 'cash',
    label: 'Resultado no mês',
    section: 'main',
    money: true,
    ownerOnly: true,
    alert: (v) => v < 0,
    to: to('/cash'),
  },
  {
    key: 'averageTicketCents',
    icon: 'tags',
    label: 'Ticket médio',
    section: 'main',
    money: true,
    to: orders('status=entregue'),
  },
  {
    key: 'cashBalanceCents',
    icon: 'cash',
    label: 'Saldo caixa',
    section: 'main',
    money: true,
    alert: (v) => v < 0,
    to: to('/cash'),
  },
  {
    key: 'openWorkOrders',
    icon: 'clipboard',
    label: 'OS abertas',
    section: 'other',
    to: orders('status=aberto&type=servico'),
  },
  {
    key: 'pendingBudgets',
    icon: 'edit',
    label: 'Orçamentos pendentes',
    section: 'other',
    to: orders('status=aberto&type=orcamento'),
  },
  {
    key: 'inProgressWorkOrders',
    icon: 'wrench',
    label: 'Em andamento',
    section: 'other',
    to: orders('status=em_andamento'),
  },
  {
    key: 'waitingPartsWorkOrders',
    icon: 'box',
    label: 'Aguard. peça',
    section: 'other',
    to: orders('status=aguardando_peca'),
  },
  { key: 'readyWorkOrders', icon: 'check', label: 'Prontas', section: 'other', to: orders('status=pronto') },
  {
    key: 'receivableCents',
    icon: 'calendar',
    label: 'A receber',
    section: 'other',
    money: true,
    to: to('/receivables'),
  },
  {
    key: 'overdueCents',
    icon: 'alert',
    label: 'Em atraso',
    section: 'other',
    money: true,
    alert: positive,
    to: to('/receivables?status=vencida'),
  },
  {
    key: 'revenueDayCents',
    icon: 'up',
    label: 'Faturamento hoje',
    section: 'other',
    money: true,
    to: to('/cash'),
  },
  {
    key: 'revenueWeekCents',
    icon: 'up',
    label: 'Faturamento semana',
    section: 'other',
    money: true,
    to: to('/cash'),
  },
  {
    key: 'expensesMonthCents',
    icon: 'down',
    label: 'Despesas mês',
    section: 'other',
    money: true,
    to: to('/cash'),
  },
  {
    key: 'cancelledWorkOrders',
    icon: 'close',
    label: 'Canceladas no mês',
    section: 'other',
    to: (d) => `/work-orders?status=cancelado&from=${d.slice(0, 8)}01`,
  },
  { key: 'totalClients', icon: 'users', label: 'Total clientes', section: 'other', to: to('/clients') },
  { key: 'totalVehicles', icon: 'car', label: 'Total veículos', section: 'other', to: to('/vehicles') },
  { key: 'totalProducts', icon: 'box', label: 'Total produtos', section: 'other', to: to('/products') },
]

export const cardValue = (card: Card, data: Dashboard) =>
  card.money ? formatMoney(data[card.key] as number) : String(data[card.key])

export interface Layout {
  order: string[]
  hidden: string[]
}

/** Escondidos para quem nunca personalizou a tela. */
export const HIDDEN_BY_DEFAULT: (keyof Dashboard)[] = [
  'cancelledWorkOrders',
  'totalClients',
  'totalVehicles',
  'totalProducts',
]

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
