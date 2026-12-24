import type { ProductGroup } from '@/types/models'

/** Nome com o caminho: "Filtros › Óleo". */
export function groupPath(groups: ProductGroup[], id: string): string {
  const group = groups.find((g) => g.id === id)
  if (!group) return '-'
  const parent = groups.find((g) => g.id === group.parentId)
  return parent ? `${parent.name} › ${group.name}` : group.name
}

export const groupOptions = (groups: ProductGroup[]) =>
  groups.map((g) => ({ value: g.id, label: `${groupPath(groups, g.id)} (${g.code})` }))
