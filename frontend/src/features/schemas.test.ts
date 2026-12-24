import { describe, expect, it } from 'vitest'
import { closeCashSchema, fieldErrors, productSchema, vehicleSchema } from './schemas'

describe('schemas', () => {
  it('converte dinheiro em centavos', () => {
    const v = productSchema.parse({
      sku: ' fil-1 ',
      groupId: '',
      code: '',
      description: ' Filtro ',
      stockQty: '2,5',
      minStockQty: '',
      costCents: '',
      salePriceCents: '1.000,10',
    })
    expect(v).toMatchObject({
      sku: 'FIL-1',
      description: 'Filtro',
      stockQty: 2.5,
      minStockQty: 0,
      salePriceCents: 100010,
    })
  })

  it('omite o estoque na edição da peça', () => {
    const v = productSchema.parse({
      sku: '',
      groupId: '',
      code: '',
      description: 'F',
      minStockQty: '',
      costCents: '',
      salePriceCents: '1',
    })
    expect(JSON.parse(JSON.stringify(v))).not.toHaveProperty('stockQty')
  })

  it('exige o valor contado no fechamento, aceitando zero', () => {
    expect(closeCashSchema.safeParse({ countedCashCents: '' }).success).toBe(false)
    expect(closeCashSchema.parse({ countedCashCents: '0' })).toEqual({ countedCashCents: 0 })
  })

  it('exige placa ou modelo', () => {
    const r = vehicleSchema.safeParse({
      clientId: 'x',
      plate: '',
      brand: '',
      model: '',
      year: '',
      color: '',
      mileage: '',
    })
    expect(r.success).toBe(false)
    if (!r.success) expect(fieldErrors(r.error).plate).toContain('placa')
  })
})
