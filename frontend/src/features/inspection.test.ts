import { expect, it } from 'vitest'
import type { Inspection } from '@/types/models'
import { fromForm, summary, toForm } from './inspection'

const inspection: Inspection = {
  fuel: 'meio',
  belongings: 'Guarda-chuva',
  notes: '',
  updatedAt: '2026-12-29T10:00:00Z',
  photos: [],
  items: [
    { code: 'estepe', state: 'ausente', note: '' },
    { code: 'lataria', state: 'avaria', note: 'risco na porta' },
  ],
}

it('envia só os itens conferidos e mantém a versão', () => {
  const form = toForm(inspection)
  form.items.pneus.state = 'ok'
  expect(fromForm(form)).toEqual({
    fuel: 'meio',
    belongings: 'Guarda-chuva',
    notes: '',
    updatedAt: '2026-12-29T10:00:00Z',
    items: [
      { code: 'lataria', state: 'avaria', note: 'risco na porta' },
      { code: 'pneus', state: 'ok', note: '' },
      { code: 'estepe', state: 'ausente', note: '' },
    ],
  })
  expect(fromForm(toForm())).toEqual({ fuel: '', belongings: '', notes: '', updatedAt: null, items: [] })
})

it('resume a vistoria sem linhas vazias', () => {
  expect(summary(inspection).map((l) => `${l.label}: ${l.text}`)).toEqual([
    'Combustível: 1/2',
    'Com avaria: Lataria e pintura (risco na porta)',
    'Não tem: Estepe',
    'Pertences: Guarda-chuva',
  ])
})
