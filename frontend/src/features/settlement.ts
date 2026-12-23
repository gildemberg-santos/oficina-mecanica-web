import type { InstallmentInput } from '@/types/models'

/** Soma meses mantendo o dia; quando ele não existe, usa o último do mês (31/01 -> 28/02). */
export function addMonths(day: string, months: number): string {
  const [year, month, date] = day.split('-').map(Number)
  const lastDay = new Date(Date.UTC(year, month + months, 0)).getUTCDate()
  return new Date(Date.UTC(year, month - 1 + months, Math.min(date, lastDay))).toISOString().slice(0, 10)
}

/** Divide o total em parcelas mensais; os centavos que sobram vão nas primeiras. */
export function splitInstallments(total: number, count: number, firstDue: string): InstallmentInput[] {
  const base = Math.floor(total / count)
  return Array.from({ length: count }, (_, i) => ({
    dueDate: addMonths(firstDue, i),
    amountCents: base + (i < total % count ? 1 : 0),
  }))
}
