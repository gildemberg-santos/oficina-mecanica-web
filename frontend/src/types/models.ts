export type Role = 'platform_admin' | 'owner' | 'operator'
export type WorkOrderStatus = 'aberto' | 'em_andamento' | 'aguardando_peca' | 'pronto' | 'entregue' | 'cancelado'
export type WorkOrderType = 'orcamento' | 'servico'
export type ItemType = 'produto' | 'servico'
export type MovementType = 'entrada' | 'saida'
export type PaymentMethod = 'dinheiro' | 'credito' | 'debito' | 'pix' | 'boleto'

export interface User {
  id: string
  name: string
  email: string
  role: Role
  active: boolean
}
export interface Company {
  id: string
  name: string
  document: string
  phone: string
  address: string
  active: boolean
  /** Taxas da maquininha em centésimos de por cento (250 = 2,50%). */
  cardFees: CardFees
  /** Muda a cada envio; vazio quando não há logo. */
  logoId: string
}
export interface CardFees {
  creditBps: number
  debitBps: number
}
/** Usuário autenticado; o administrador da plataforma não tem empresa. */
/** Funcionalidades que o administrador liga e desliga; a lista fica no servidor. */
export type FeatureKey = 'approval_link' | 'inspection' | 'whatsapp' | 'receivables'
export interface FeatureStatus {
  key: string
  name: string
  description: string
  /** Chave geral. */
  enabled: boolean
}
export interface Account {
  id: string
  name: string
  email: string
  role: Role
  company: Company | null
  /** O administrador da plataforma dentro da empresa, como owner. */
  impersonating?: boolean
  /** Situação das funcionalidades opcionais na empresa (ADR 0013). */
  features?: Partial<Record<FeatureKey, boolean>>
}
/** Empresa na lista do administrador, com o resumo da equipe. */
export interface CompanyOverview extends Company {
  ownerEmail: string
  users: number
  lastAccessAt?: string
  /** Exceções da empresa à chave geral das funcionalidades. */
  featureOverrides: Record<string, boolean>
}
export interface Client {
  id: string
  name: string
  document: string
  phone: string
  whatsapp: string
  email: string
  address: string
}
export interface Vehicle {
  id: string
  clientId: string
  plate: string
  model: string
  brand: string
  year: number
  color: string
  mileage: number
}
export interface ProductGroup {
  id: string
  name: string
  /** Grupo principal; vazio quando este é o principal. */
  parentId: string
  prefix: string
  /** Caminho até o grupo, como FIL-OLE; inicia o código interno das peças. */
  code: string
}
export interface Product {
  id: string
  /** Código interno, gerado pelo servidor a partir do grupo; vazio só em cadastros antigos. */
  sku: string
  groupId: string
  code: string
  description: string
  stockQty: number
  minStockQty: number
  costCents: number
  salePriceCents: number
}
export interface ServiceItem {
  id: string
  description: string
  priceCents: number
}
/** Peça ou serviço encontrado na busca de itens da OS. */
export interface CatalogItem {
  type: ItemType
  refId: string
  sku: string
  code: string
  description: string
  unitPriceCents: number
  /** Só em peças. */
  stockQty?: number
}
export interface WorkOrderItem {
  type: ItemType
  refId: string
  /** Código interno da peça no lançamento; ausente em serviços e em OS antigas. */
  sku?: string
  description: string
  quantity: number
  unitPriceCents: number
  totalCents: number
  /** Custo unitário da peça; ausente em serviços e em OS antigas. */
  costCents?: number
}
export interface BudgetDecision {
  result: 'aprovado' | 'aprovado_parcial' | 'recusado'
  at: string
  note: string
  quotedTotalCents: number
  /** O próprio cliente respondeu, pelo link. */
  online?: boolean
}
/** Link em que o cliente responde ao orçamento. O token só vem quando o link é gerado. */
export interface ApprovalLink {
  createdAt: string
  /** Versão do orçamento que o link mostra; editar o orçamento o invalida. */
  orderUpdatedAt: string
}
export interface ApprovalLinkResult {
  token: string
  workOrder: WorkOrder
}
export type PublicBudgetState = 'pendente' | 'respondido' | 'vencido' | 'alterado' | 'encerrado'
/** O orçamento para quem abre o link; itens e valores só vêm enquanto pendente. */
export interface PublicBudget {
  state: PublicBudgetState
  number: number
  companyName: string
  companyPhone: string
  vehicleName?: string
  vehiclePlate?: string
  validUntil?: string
  items?: Pick<WorkOrderItem, 'type' | 'description' | 'quantity' | 'unitPriceCents' | 'totalCents'>[]
  totalCents?: number
  updatedAt?: string
  result?: BudgetDecision['result']
  answeredAt?: string
}
export type MessageKind = 'orcamento' | 'veiculo_pronto'
/** Último envio ao cliente. "aberta": o WhatsApp foi aberto, sem confirmação de que a mensagem saiu. */
export interface OrderMessage {
  channel: 'link' | 'automatico'
  status: 'aberta' | 'enviando' | 'aceita' | 'falhou'
  at: string
  /** Versão da OS que a mensagem descreve. */
  orderUpdatedAt: string
}
export interface MessagePreview {
  kind: MessageKind
  channel: OrderMessage['channel']
  to: string
  text: string
  /** Só no canal link. */
  url?: string
  updatedAt: string
}
export type InspectionState = 'ok' | 'avaria' | 'ausente'
export interface InspectionItem {
  code: string
  state: InspectionState
  note: string
}
export interface InspectionPhoto {
  id: string
  /** Código do item fotografado; vazio nas fotos gerais. */
  item: string
  createdAt: string
}
/** Checklist da entrada do veículo; o que não foi conferido fica vazio ou fora da lista. */
export interface InspectionInput {
  fuel: string
  items: InspectionItem[]
  belongings: string
  notes: string
  /** Versão do checklist, que as fotos não mudam; nulo antes da primeira gravação. */
  updatedAt: string | null
}
export interface Inspection extends InspectionInput {
  photos: InspectionPhoto[]
}
export interface WorkOrder {
  id: string
  number: number
  clientId: string
  clientName: string
  vehicleId: string
  vehiclePlate: string
  vehicleName: string
  status: WorkOrderStatus
  type: WorkOrderType
  openedAt: string
  closedAt: string | null
  mileage: number
  notes: string
  items: WorkOrderItem[]
  totalCents: number
  updatedAt: string
  /** Último dia de validade do orçamento (AAAA-MM-DD). */
  validUntil?: string
  /** Orçamento pendente com a validade vencida. */
  expired: boolean
  decision?: BudgetDecision
  approvalLink?: ApprovalLink
  refusedItems?: WorkOrderItem[]
  inspection?: Inspection
  paidCents: number
  balanceCents: number
  /** Parte do saldo que não está em parcelas. */
  uncoveredCents: number
  messages?: Partial<Record<MessageKind, OrderMessage>>
  payments?: CashMovement[]
  receivables?: Receivable[]
}
export type ReceivableStatus = 'aberta' | 'vencida' | 'paga'
export interface Receivable {
  id: string
  workOrderId: string
  orderNumber: number
  clientName: string
  installment: number
  count: number
  dueDate: string
  amountCents: number
  receivedCents: number
  balanceCents: number
  status: ReceivableStatus
}
export interface PaymentInput {
  amountCents: number
  paymentMethod: PaymentMethod
}
export interface InstallmentInput {
  dueDate: string
  amountCents: number
}
/** Divisão do saldo da OS na entrega. */
export interface SettlementInput {
  payments: PaymentInput[]
  installments: InstallmentInput[]
}
/** Itens aceitos, pela posição na OS; updatedAt é a versão avaliada pelo cliente. */
export interface ApprovalInput {
  approvedItems: number[]
  updatedAt: string
  note: string
}
export interface WorkOrderInput {
  clientId: string
  vehicleId: string
  type: WorkOrderType
  mileage: number
  notes: string
  validUntil: string
  items: Pick<WorkOrderItem, 'type' | 'refId' | 'quantity' | 'unitPriceCents'>[]
}
export interface CashRegister {
  id: string
  status: 'open' | 'closed'
  openedAt: string
  closedAt: string | null
  openingBalanceCents: number
  closingBalanceCents: number
  /** Conferência da gaveta; ausente em caixas abertos ou fechados antes dela existir. */
  expectedCashCents?: number
  countedCashCents?: number
  differenceCents?: number
}
export interface CashMovement {
  id: string
  cashRegisterId: string
  type: MovementType
  category: string
  description: string
  amountCents: number
  paymentMethod: PaymentMethod
  createdAt: string
  workOrderId?: string
  feeOf?: string
}
export type MovementInput = Pick<CashMovement, 'type' | 'category' | 'description' | 'amountCents' | 'paymentMethod'>
export interface MethodSummary {
  paymentMethod: PaymentMethod
  entriesCents: number
  exitsCents: number
  balanceCents: number
}
export interface CashDetail {
  register: CashRegister
  movements: CashMovement[]
  summary: {
    entriesCents: number
    exitsCents: number
    balanceCents: number
    drawerCents: number
    byMethod: MethodSummary[]
  }
}
export interface DashboardCharts {
  today: string
  receivablesByDue: {
    overdueCents: number
    next7DaysCents: number
    days8To30Cents: number
    after30DaysCents: number
    totalCents: number
  }
  /** Os últimos 6 meses, do mais antigo ao atual. */
  months: { month: string; revenueCents: number; expensesCents: number }[]
  previousPeriod: { from: string; to: string; revenueCents: number }
  deliveredMix: { partsCents: number; servicesCents: number }
}
export interface Dashboard {
  today: string
  openWorkOrders: number
  pendingBudgets: number
  inProgressWorkOrders: number
  waitingPartsWorkOrders: number
  readyWorkOrders: number
  deliveredTodayWorkOrders: number
  cancelledWorkOrders: number
  staleWorkOrders: number
  revenueDayCents: number
  revenueWeekCents: number
  revenueMonthCents: number
  expensesMonthCents: number
  resultMonthCents: number
  averageTicketCents: number
  receivableCents: number
  overdueCents: number
  cashBalanceCents: number
  clientsToday: number
  totalClients: number
  totalVehicles: number
  totalProducts: number
  lowStockProducts: number
}
export interface AuditLog {
  id: string
  entity: string
  entityId: string
  action: string
  actorId: string
  /** Feito pelo administrador da plataforma. */
  byAdmin?: boolean
  createdAt: string
}

export interface PasswordChange {
  currentPassword: string
  newPassword: string
}

export interface ListMeta {
  total: number
  /** Saldo de todas as parcelas do filtro, só em contas a receber. */
  balanceCents?: number
}
export interface ListResult<T> {
  items: T[]
  meta: ListMeta
}
