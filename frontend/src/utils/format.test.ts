import { describe, expect, it } from 'vitest'
import { formatDay, centsToInput, formatDate, formatPlate, parseMoney, parseQuantity, todayISO } from './format'

describe('parseMoney', () => {
  it.each([
    ['10', 1000],
    ['0,29', 29],
    ['1.234,56', 123456],
    ['R$ 1,5', 150],
    ['19.90', 1990],
    ['1.000', 100000],
  ])('%s -> %i', (text, cents) => expect(parseMoney(text)).toBe(cents))

  it.each(['', 'abc', '-1', '1,234', '1,2,3'])('rejeita %s', (text) => expect(parseMoney(text)).toBeNull())
})

describe('formatação', () => {
  it('formata campos e placa', () => {
    expect(centsToInput(123405)).toBe('1234,05')
    expect(centsToInput(-5)).toBe('-0,05')
    expect(formatPlate('ABC1D23')).toBe('ABC-1D23')
    expect(parseQuantity('0,5')).toBe(0.5)
    expect(parseQuantity('1,2345')).toBeNull()
  })

  it('usa o fuso de Fortaleza', () => {
    expect(todayISO(new Date('2026-06-01T01:00:00Z'))).toBe('2026-05-31')
    expect(formatDate('2026-06-01T01:00:00Z')).toContain('31/05/2026')
    expect(formatDate(null)).toBe('-')
  })
})

it('formata data sem hora sem mudar o dia', () => {
  expect(formatDay('2026-12-31')).toBe('31/12/2026')
})
