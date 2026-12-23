import type {
  BudgetDecision,
  ItemType,
  PaymentMethod,
  ReceivableStatus,
  WorkOrder,
  WorkOrderStatus,
  WorkOrderType,
} from '@/types/models'

export const STATUS_LABEL: Record<WorkOrderStatus, string> = {
  aberto: 'Aberto',
  em_andamento: 'Em andamento',
  aguardando_peca: 'Aguard. peça',
  pronto: 'Pronto',
  entregue: 'Entregue',
  cancelado: 'Cancelado',
}
export const TYPE_LABEL: Record<WorkOrderType, string> = { servico: 'Serviço', orcamento: 'Orçamento' }
export const DECISION_LABEL: Record<BudgetDecision['result'], string> = {
  aprovado: 'Aprovado',
  aprovado_parcial: 'Aprovado em parte',
  recusado: 'Recusado',
}
export const ITEM_LABEL: Record<ItemType, string> = { produto: 'Peça', servico: 'Serviço' }
export const PAYMENT_LABEL: Record<PaymentMethod, string> = {
  dinheiro: 'Dinheiro',
  pix: 'Pix',
  credito: 'Crédito',
  debito: 'Débito',
  boleto: 'Boleto',
}
export const PAYMENT_OPTIONS = Object.entries(PAYMENT_LABEL).map(([value, label]) => ({ value, label }))
export const RECEIVABLE_LABEL: Record<ReceivableStatus, string> = { aberta: 'Aberta', vencida: 'Vencida', paga: 'Paga' }
export const CASH_CATEGORIES = [
  'Venda de Serviço',
  'Venda de Peça',
  'Pagamento OS',
  'Despesa Operacional',
  'Compra de Peças',
  'Taxa de Cartão',
  'Devolução',
  'Retirada',
  'Aporte',
  'Outros',
]

/** Botões de avanço de status, como no app original. O servidor valida as transições. */
export const STATUS_ACTIONS: { from: WorkOrderStatus[]; to: WorkOrderStatus; label: string }[] = [
  { from: ['aberto'], to: 'em_andamento', label: 'Iniciar serviço' },
  { from: ['em_andamento'], to: 'aguardando_peca', label: 'Aguardar peça' },
  { from: ['aguardando_peca'], to: 'em_andamento', label: 'Peça chegou' },
  { from: ['em_andamento', 'aguardando_peca'], to: 'pronto', label: 'Finalizar serviço' },
  { from: ['pronto'], to: 'entregue', label: 'Entregar veículo' },
]

/** Orçamento à espera da resposta do cliente. */
export const isPendingBudget = (o: Pick<WorkOrder, 'type' | 'status'>) =>
  o.type === 'orcamento' && o.status === 'aberto'

export const isFinal = (status: WorkOrderStatus) => status === 'entregue' || status === 'cancelado'
