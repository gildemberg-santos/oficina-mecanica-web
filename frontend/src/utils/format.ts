const TIME_ZONE = 'America/Fortaleza'
const brl = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })
const dateTime = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short', timeZone: TIME_ZONE })

export const formatMoney = (cents: number) => brl.format(cents / 100)

/** Valor para campo de formulário: 123456 -> "1234,56". */
export function centsToInput(cents: number): string {
  const sign = cents < 0 ? '-' : ''
  const abs = Math.abs(cents)
  return `${sign}${Math.trunc(abs / 100)},${String(abs % 100).padStart(2, '0')}`
}

/** Converte "1.234,56" em centavos sem usar ponto flutuante. Retorna null se inválido. */
export function parseMoney(text: string): number | null {
  const value = text.replace(/R\$|\s/g, '')
  const match = /^(\d{1,3}(?:\.\d{3})+|\d+)(?:,(\d{1,2}))?$/.exec(value) ?? /^(\d+)\.(\d{1,2})$/.exec(value)
  if (!match) return null
  const cents = Number(match[1].replace(/\./g, '')) * 100 + Number((match[2] ?? '').padEnd(2, '0'))
  return Number.isSafeInteger(cents) ? cents : null
}

/** Quantidade com até 3 casas, aceitando vírgula. Retorna null se inválida. */
export function parseQuantity(text: string): number | null {
  const value = text.trim().replace(',', '.')
  return /^-?\d+(\.\d{1,3})?$/.test(value) ? Number(value) : null
}

export const formatQuantity = (n: number) => n.toLocaleString('pt-BR', { maximumFractionDigits: 3 })

export const formatDate = (iso?: string | null) => (iso ? dateTime.format(new Date(iso)) : '-')

/** Data sem hora: "2026-12-31" -> "31/12/2026". */
export const formatDay = (day: string) => day.split('-').reverse().join('/')

export const todayISO = (now = new Date()) => now.toLocaleDateString('en-CA', { timeZone: TIME_ZONE })

export function formatPlate(plate: string): string {
  return plate.length === 7 ? `${plate.slice(0, 3)}-${plate.slice(3)}` : plate
}
