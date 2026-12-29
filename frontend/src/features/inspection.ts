import type { Inspection, InspectionInput, InspectionState } from '@/types/models'

/** Mesmo limite do servidor, que é quem decide. */
export const MAX_PHOTOS = 12

/** Itens conferidos na entrada, na ordem da volta ao redor do veículo. */
export const INSPECTION_ITEMS: { code: string; label: string }[] = [
  { code: 'lataria', label: 'Lataria e pintura' },
  { code: 'para_choques', label: 'Para-choques' },
  { code: 'vidros', label: 'Vidros e retrovisores' },
  { code: 'farois', label: 'Faróis e lanternas' },
  { code: 'pneus', label: 'Pneus e rodas' },
  { code: 'painel', label: 'Painel e luzes de alerta' },
  { code: 'interior', label: 'Bancos e interior' },
  { code: 'som', label: 'Som e multimídia' },
  { code: 'estepe', label: 'Estepe' },
  { code: 'macaco', label: 'Macaco e chave de roda' },
  { code: 'triangulo', label: 'Triângulo' },
  { code: 'documento', label: 'Documento do veículo' },
]
export const STATE_LABEL: Record<InspectionState, string> = { ok: 'OK', avaria: 'Avaria', ausente: 'Não tem' }
export const FUEL_LABEL: Record<string, string> = {
  reserva: 'Reserva',
  um_quarto: '1/4',
  meio: '1/2',
  tres_quartos: '3/4',
  cheio: 'Cheio',
}

export const itemLabel = (code: string) => INSPECTION_ITEMS.find((i) => i.code === code)?.label ?? 'Foto geral'

export interface InspectionForm extends Omit<InspectionInput, 'items'> {
  items: Record<string, { state: InspectionState | ''; note: string }>
}

export function toForm(inspection?: Inspection): InspectionForm {
  const { fuel = '', belongings = '', notes = '', updatedAt = null, items = [] } = inspection ?? {}
  const answers = INSPECTION_ITEMS.map(({ code }) => {
    const saved = items.find((i) => i.code === code)
    return [code, { state: saved?.state ?? '', note: saved?.note ?? '' }] as const
  })
  return { fuel, belongings, notes, updatedAt, items: Object.fromEntries(answers) }
}

/** Só vão ao servidor os itens conferidos. */
export function fromForm({ items, ...form }: InspectionForm): InspectionInput {
  return {
    ...form,
    items: INSPECTION_ITEMS.flatMap(({ code }) => {
      const { state, note } = items[code]
      return state ? [{ code, state, note }] : []
    }),
  }
}

/** Linhas do resumo: cada avaria com sua observação e os demais itens agrupados. */
export function summary(inspection: Inspection): { label: string; text: string; alert?: boolean }[] {
  const named = inspection.items.map((i) => ({ ...i, text: itemLabel(i.code) + (i.note ? ` (${i.note})` : '') }))
  const group = (state: InspectionState) =>
    named
      .filter((i) => i.state === state)
      .map((i) => i.text)
      .join(', ')
  return [
    { label: 'Combustível', text: FUEL_LABEL[inspection.fuel] ?? '' },
    { label: 'Com avaria', text: group('avaria'), alert: true },
    { label: 'Não tem', text: group('ausente') },
    { label: 'OK', text: group('ok') },
    { label: 'Pertences', text: inspection.belongings },
    { label: 'Observações', text: inspection.notes },
  ].filter((line) => line.text)
}
