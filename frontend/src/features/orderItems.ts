import type { CatalogItem, ItemType, WorkOrderItem } from '@/types/models'
import { centsToInput, parseMoney, parseQuantity } from '@/utils/format'

export interface DraftItem {
  type: ItemType
  refId: string
  sku?: string
  description: string
  quantity: string
  price: string
}

export const toDraft = (i: WorkOrderItem): DraftItem => ({
  type: i.type,
  refId: i.refId,
  sku: i.sku,
  description: i.description,
  quantity: String(i.quantity).replace('.', ','),
  price: centsToInput(i.unitPriceCents),
})

/** Adicionar um item já lançado soma 1 à quantidade, como no app original. */
export function addItem(items: DraftItem[], { type, refId, sku, description, unitPriceCents }: CatalogItem) {
  const existing = items.find((i) => i.type === type && i.refId === refId)
  if (existing) existing.quantity = String((parseQuantity(existing.quantity) ?? 0) + 1).replace('.', ',')
  else items.push({ type, refId, sku, description, quantity: '1', price: centsToInput(unitPriceCents) })
}

/** Item que o Enter adiciona sem escolha na lista: código interno ou do fabricante igual ao texto, ou resultado único. */
export function directMatch(results: CatalogItem[], text: string): CatalogItem | undefined {
  const wanted = text.trim().toLowerCase()
  if (!wanted) return undefined
  const exact = results.filter((i) => [i.sku, i.code].some((c) => c.toLowerCase() === wanted))
  const candidates = exact.length ? exact : results
  return candidates.length === 1 ? candidates[0] : undefined
}

/** Converte para o contrato da API; null se algum valor for inválido. */
export function toPayload(items: DraftItem[]) {
  const out = []
  for (const i of items) {
    const quantity = parseQuantity(i.quantity)
    const unitPriceCents = parseMoney(i.price)
    if (quantity === null || quantity <= 0 || unitPriceCents === null) return null
    out.push({ type: i.type, refId: i.refId, quantity, unitPriceCents })
  }
  return out
}

/** Prévia exibida enquanto se edita; o total oficial é calculado pelo servidor. */
export function previewTotal(items: DraftItem[]): number {
  return items.reduce((sum, i) => sum + Math.round((parseMoney(i.price) ?? 0) * (parseQuantity(i.quantity) ?? 0)), 0)
}
