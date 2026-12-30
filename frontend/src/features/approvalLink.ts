import type { MessagePreview } from '@/types/models'

/** O token fica depois do #: o navegador não o envia na URL, e ele não aparece em logs de acesso. */
export const approvalUrl = (token: string, origin = window.location.origin) => `${origin}/orcamento#${token}`

/** Acrescenta à mensagem do orçamento o link em que o cliente responde. */
export function withApprovalLink(preview: MessagePreview, link: string): MessagePreview {
  const text = `${preview.text}\n\nPara ver e aprovar pelo celular: ${link}`
  return { ...preview, text, url: `https://wa.me/${preview.to}?text=${encodeURIComponent(text)}` }
}
