export interface Client {
  id: string; name: string; document: string; phone: string; whatsapp: string; email: string; address: string; createdAt?: string;
}
export interface Vehicle {
  id: string; clientId: string; plate: string; model: string; brand: string; year: number; color: string; mileage: number;
}
export interface Product {
  id: string; code: string; description: string; stockQty: number; minStockQty: number; costCents: number; salePriceCents: number; active: boolean;
}
export interface ServiceItem {
  id: string; description: string; priceCents: number; active: boolean;
}
export interface WorkOrderItem {
  type: 'product'|'service'; refId: string; description: string; quantity: number; unitPriceCents: number; totalCents: number;
}
export type WorkOrderStatus = 'aberto'|'em_andamento'|'aguardando_peca'|'pronto'|'entregue'|'cancelado';
export interface WorkOrder {
  id: string; number: number; clientId: string; vehicleId?: string|null; status: WorkOrderStatus; type: 'orcamento'|'servico';
  openedAt: string; closedAt?: string|null; mileage: number; notes: string; items: WorkOrderItem[]; totalCents: number;
}
export interface CashRegister {
  id: string; openedAt: string; closedAt?: string|null; openingBalanceCents: number; closingBalanceCents: number; status: 'open'|'closed';
}
export interface CashMovement {
  id: string; cashRegisterId: string; type: 'entrada'|'saida'; category: string; description: string; amountCents: number; paymentMethod: string; workOrderId?: string|null; createdAt: string;
}
export interface User { id: string; name: string; email: string; role: 'owner'|'operator'; active: boolean; }
