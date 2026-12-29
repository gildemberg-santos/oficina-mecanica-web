import type { MessageKind, OrderMessage, WorkOrder } from '@/types/models'
import { formatDate } from '@/utils/format'
import { isPendingBudget } from './labels'

const KIND_LABEL: Record<MessageKind, string> = { orcamento: 'orçamento', veiculo_pronto: 'aviso de veículo pronto' }
const STATUS_LABEL: Record<OrderMessage['status'], string> = {
  aberta: 'aberto para envio em',
  enviando: 'com envio não confirmado em',
  aceita: 'enviado em',
  falhou: 'com falha no envio em',
}

/** Último envio de cada mensagem, avisando quando o orçamento pendente mudou depois dele. */
export function messageHistory(order: WorkOrder): string[] {
  return Object.entries(order.messages ?? {}).map(([key, message]) => {
    const kind = key as MessageKind
    const outdated = kind === 'orcamento' && isPendingBudget(order) && message.orderUpdatedAt !== order.updatedAt
    return `${KIND_LABEL[kind]} ${STATUS_LABEL[message.status]} ${formatDate(message.at)}${outdated ? ' (alterado depois; envie de novo)' : ''}`
  })
}
