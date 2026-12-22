import { describe, expect, it } from 'vitest'
import { fieldErrors, productSchema, vehicleSchema } from './schemas'

describe('schemas', () => {
  it('converte dinheiro em centavos', () => {
    const v = productSchema.parse({
      code: '',
      description: ' Filtro ',
      stockQty: '2,5',
      minStockQty: '',
      costCents: '',
      salePriceCents: '1.000,10',
    })
    expect(v).toMatchObject({ description: 'Filtro', stockQty: 2.5, minStockQty: 0, salePriceCents: 100010 })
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
