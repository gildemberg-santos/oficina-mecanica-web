import { describe, expect, it } from 'vitest'
import type { WorkOrder } from '@/types/models'
import { messageHistory } from './messages'

const order = (extra: object) =>
  ({
    type: 'orcamento',
    status: 'aberto',
    updatedAt: 'v1',
    messages: { orcamento: { channel: 'link', status: 'aberta', at: '2026-12-28T12:00:00Z', orderUpdatedAt: 'v1' } },
    ...extra,
  }) as unknown as WorkOrder

describe('messageHistory', () => {
  it('diz que o link foi aberto, sem afirmar que a mensagem foi enviada', () => {
    const [line] = messageHistory(order({}))
    expect(line).toMatch(/^orçamento aberto para envio em 28\/12\/2026/)
    expect(line).not.toContain('envie de novo')
    expect(messageHistory(order({ messages: undefined }))).toEqual([])
  })

  it('avisa quando o orçamento pendente mudou depois do envio', () => {
    expect(messageHistory(order({ updatedAt: 'v2' }))[0]).toContain('envie de novo')
    expect(messageHistory(order({ updatedAt: 'v2', type: 'servico' }))[0]).not.toContain('envie de novo')
  })
})
