import type { IconName } from '@/components/icons'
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
  icon: IconName
  money?: boolean
  alert?: (value: number) => boolean
  to: (today: string) => string
}

const orders = (query: string) => () => `/work-orders?${query}`
const to = (path: string) => () => path
const positive = (v: number) => v > 0

export const CARDS: Card[] = [
  {
    key: 'openWorkOrders',
    icon: 'clipboard',
    label: 'OS abertas',
    section: 'os',
    to: orders('status=aberto&type=servico'),
  },
  {
    key: 'pendingBudgets',
    icon: 'edit',
    label: 'Orçamentos pendentes',
    section: 'os',
    to: orders('status=aberto&type=orcamento'),
  },
  {
    key: 'inProgressWorkOrders',
    icon: 'wrench',
    label: 'Em andamento',
    section: 'os',
    to: orders('status=em_andamento'),
  },
  {
    key: 'waitingPartsWorkOrders',
    icon: 'box',
    label: 'Aguard. peça',
    section: 'os',
    to: orders('status=aguardando_peca'),
  },
  { key: 'readyWorkOrders', icon: 'check', label: 'Prontas', section: 'os', to: orders('status=pronto') },
  {
    key: 'deliveredTodayWorkOrders',
    icon: 'car',
    label: 'Entregues hoje',
    section: 'os',
    to: (d) => `/work-orders?status=entregue&from=${d}&to=${d}`,
  },
  {
    key: 'cancelledWorkOrders',
    icon: 'close',
    label: 'Canceladas no mês',
    section: 'os',
    to: (d) => `/work-orders?status=cancelado&from=${d.slice(0, 8)}01`,
  },
  {
    key: 'staleWorkOrders',
    icon: 'clock',
    label: 'Abertas há +7 dias',
    section: 'os',
    alert: positive,
    to: orders('stale=true'),
  },
  {
    key: 'revenueDayCents',
    icon: 'up',
    label: 'Faturamento hoje',
    section: 'financeiro',
    money: true,
    to: to('/cash'),
  },
  {
    key: 'revenueWeekCents',
    icon: 'up',
    label: 'Faturamento semana',
    section: 'financeiro',
    money: true,
    to: to('/cash'),
  },
  {
    key: 'revenueMonthCents',
    icon: 'up',
    label: 'Faturamento mês',
    section: 'financeiro',
    money: true,
    to: to('/cash'),
  },
  {
    key: 'expensesMonthCents',
    icon: 'down',
    label: 'Despesas mês',
    section: 'financeiro',
    money: true,
    to: to('/cash'),
  },
  {
    key: 'averageTicketCents',
    icon: 'tags',
    label: 'Ticket médio',
    section: 'financeiro',
    money: true,
    to: orders('status=entregue'),
  },
  {
    key: 'receivableCents',
    icon: 'calendar',
    label: 'A receber',
    section: 'financeiro',
    money: true,
    to: to('/receivables'),
  },
  {
    key: 'overdueCents',
    icon: 'alert',
    label: 'Em atraso',
    section: 'financeiro',
    money: true,
    alert: positive,
    to: to('/receivables?status=vencida'),
  },
  {
    key: 'cashBalanceCents',
    icon: 'cash',
    label: 'Saldo caixa',
    section: 'financeiro',
    money: true,
    alert: (v) => v < 0,
    to: to('/cash'),
  },
  {
    key: 'clientsToday',
    icon: 'users',
    label: 'Clientes hoje',
    section: 'cadastros',
    to: (d) => `/work-orders?from=${d}&to=${d}`,
  },
  { key: 'totalClients', icon: 'users', label: 'Total clientes', section: 'cadastros', to: to('/clients') },
  { key: 'totalVehicles', icon: 'car', label: 'Total veículos', section: 'cadastros', to: to('/vehicles') },
  { key: 'totalProducts', icon: 'box', label: 'Total produtos', section: 'cadastros', to: to('/products') },
  {
    key: 'lowStockProducts',
    icon: 'alert',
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
