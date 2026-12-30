import { describe, expect, it } from 'vitest'
import { approvalUrl, withApprovalLink } from './approvalLink'

describe('link de aprovação', () => {
  it('leva o token depois do #, fora do que o navegador envia ao servidor', () => {
    const url = new URL(approvalUrl('abc123', 'https://oficina.example'))
    expect(url.pathname + url.search).toBe('/orcamento')
    expect(url.hash).toBe('#abc123')
  })

  it('entra no texto e no endereço do WhatsApp, sem perder o #', () => {
    const link = approvalUrl('abc123', 'https://oficina.example')
    const message = withApprovalLink(
      { kind: 'orcamento', channel: 'link', to: '5585999990000', text: 'Óleo & filtro', url: 'x', updatedAt: 'v1' },
      link,
    )
    const url = new URL(message.url!)
    expect(url.pathname).toBe('/5585999990000')
    expect(url.hash).toBe('')
    expect(url.searchParams.get('text')).toBe(message.text)
    expect(message.text).toMatch(/^Óleo & filtro\n[\s\S]*https:\/\/oficina\.example\/orcamento#abc123$/)
  })
})
