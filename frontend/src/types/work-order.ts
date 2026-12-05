export type WorkOrderStatus = 'aberto' | 'em_andamento' | 'aguardando_peca' | 'pronto' | 'entregue' | 'cancelado'
export type WorkOrderType = 'orcamento' | 'servico'
export type WorkOrderItemType = 'product' | 'service'

export interface WorkOrderItem {
  type: WorkOrderItemType
  refId: string
  description: string
  quantity: number
  unitPriceCents: number
  totalCents: number
}

export interface WorkOrder {
  id: string
  number: number
  clientId: string
  vehicleId?: string | null
  status: WorkOrderStatus
  type: WorkOrderType
  openedAt: string
  closedAt?: string | null
  mileage: number
  notes: string
  items: WorkOrderItem[]
  totalCents: number
}
