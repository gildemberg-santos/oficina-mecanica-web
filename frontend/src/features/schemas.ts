import { z } from 'zod'
import { parseMoney, parseQuantity } from '@/utils/format'

// Os formulários trabalham com texto; os schemas convertem para o contrato da API.
// A validação autoritativa é sempre a do servidor.
const text = z.string().trim()
const money = text.transform((v, ctx) => {
  const cents = parseMoney(v || '0')
  if (cents === null) {
    ctx.addIssue({ code: 'custom', message: 'Valor inválido' })
    return z.NEVER
  }
  return cents
})
const quantity = text.transform((v, ctx) => {
  const n = parseQuantity(v || '0')
  if (n === null) {
    ctx.addIssue({ code: 'custom', message: 'Quantidade inválida' })
    return z.NEVER
  }
  return n
})
const integer = text.regex(/^\d*$/, 'Informe um número inteiro').transform(Number)

export const clientSchema = z.object({
  name: text.min(1, 'Nome é obrigatório'),
  document: text,
  phone: text,
  whatsapp: text,
  email: z.union([z.literal(''), text.email('E-mail inválido')]),
  address: text,
})

export const vehicleSchema = z
  .object({
    clientId: text.min(1, 'Selecione o cliente'),
    plate: text,
    brand: text,
    model: text,
    year: integer,
    color: text,
    mileage: integer,
  })
  .refine((v) => v.plate || v.model, { message: 'Preencha ao menos a placa ou o modelo', path: ['plate'] })

const upper = text.transform((v) => v.toUpperCase())

export const productGroupSchema = z.object({
  name: text.min(1, 'Nome é obrigatório'),
  prefix: upper.pipe(z.string().regex(/^[A-Z0-9]{2,5}$/, 'Use de 2 a 5 letras ou números, sem acento')),
})

export const productSchema = z.object({
  // Vazio: o servidor gera o SKU ou mantém o atual.
  sku: upper.pipe(
    z.string().regex(/^([A-Z0-9][A-Z0-9./_-]{0,29})?$/, 'Use até 30 letras sem acento, números, hífen, ponto ou barra'),
  ),
  groupId: text,
  code: text,
  description: text.min(1, 'Descrição é obrigatória'),
  // Só na criação; depois o estoque muda por movimentação.
  stockQty: quantity.optional(),
  minStockQty: quantity,
  costCents: money,
  salePriceCents: money.refine((v) => v > 0, 'Preço de venda inválido'),
})

export const serviceSchema = z.object({ description: text.min(1, 'Descrição é obrigatória'), priceCents: money })

export const movementSchema = z.object({
  type: z.enum(['entrada', 'saida']),
  category: text.min(1, 'Escolha a categoria'),
  description: text.min(1, 'Descrição é obrigatória'),
  amountCents: money.refine((v) => v > 0, 'Valor inválido'),
  paymentMethod: z.enum(['dinheiro', 'credito', 'debito', 'pix', 'boleto']),
})

export const paymentSchema = z.object({
  amountCents: money.refine((v) => v > 0, 'Valor inválido'),
  paymentMethod: z.enum(['dinheiro', 'credito', 'debito', 'pix', 'boleto']),
})

export const dueDateSchema = z.object({ dueDate: text.min(1, 'Informe o vencimento') })

/** "3,49" (%) vira 349: a mesma conversão de reais em centavos. */
const percent = money.refine((v) => v <= 5000, 'A taxa deve ficar entre 0 e 50%')
export const cardFeesSchema = z.object({ creditBps: percent, debitBps: percent })

export const closeCashSchema = z.object({
  countedCashCents: text.min(1, 'Informe o valor contado').pipe(money),
})

const newPassword = z.string().min(12, 'A senha deve ter ao menos 12 caracteres')

export const userSchema = z.object({
  name: text.min(1, 'Nome é obrigatório'),
  email: text.email('E-mail inválido'),
  password: z.literal('').or(newPassword),
  role: z.enum(['owner', 'operator']),
  active: z.boolean(),
})

const companyFields = {
  name: text.min(1, 'Nome da empresa é obrigatório'),
  document: text,
  phone: text,
  address: text,
}
export const newCompanySchema = z.object({
  ...companyFields,
  ownerName: text.min(1, 'Nome do responsável é obrigatório'),
  ownerEmail: text.email('E-mail inválido'),
  ownerPassword: newPassword,
})
export const companySchema = z.object({ ...companyFields, active: z.boolean() })
export const resetPasswordSchema = z.object({ email: text.email('E-mail inválido'), password: newPassword })

export const changePasswordSchema = z
  .object({ currentPassword: z.string().min(1, 'Informe a senha atual'), newPassword, confirmation: z.string() })
  .refine((v) => v.newPassword === v.confirmation, { message: 'As senhas não conferem', path: ['confirmation'] })
  .transform(({ currentPassword, newPassword }) => ({ currentPassword, newPassword }))

/** Primeira mensagem de erro por campo. */
export function fieldErrors(error: z.ZodError): Record<string, string> {
  const out: Record<string, string> = {}
  for (const issue of error.issues) out[String(issue.path[0])] ??= issue.message
  return out
}
