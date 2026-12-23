import { describe, expect, it } from 'vitest'
import { addMonths, splitInstallments } from './settlement'

describe('parcelas', () => {
  it('soma exatamente o total', () => {
    const parts = splitInstallments(10000, 3, '2026-12-15')
    expect(parts.map((p) => p.amountCents)).toEqual([3334, 3333, 3333])
    expect(parts.map((p) => p.dueDate)).toEqual(['2026-12-15', '2027-01-15', '2027-02-15'])
  })

  it('usa o último dia quando o mês é mais curto, sem perder o dia original', () => {
    expect([0, 1, 2].map((n) => addMonths('2027-01-31', n))).toEqual(['2027-01-31', '2027-02-28', '2027-03-31'])
  })
})
