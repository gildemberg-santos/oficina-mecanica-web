<script setup lang="ts">
import { computed, ref } from 'vue'
import { PAYMENT_LABEL } from '@/features/labels'
import { addMonths, splitInstallments } from '@/features/settlement'
import type { PaymentInput, PaymentMethod, SettlementInput } from '@/types/models'
import { centsToInput, formatDay, formatMoney, parseMoney, todayISO } from '@/utils/format'
import ModalDialog from './ModalDialog.vue'

const props = defineProps<{
  balance: number
  busy: boolean
  /** Sem parcelas: o saldo todo é recebido agora. */
  cashOnly?: boolean
}>()
const emit = defineEmits<{ submit: [settlement: SettlementInput]; close: [] }>()

const rows = ref<{ method: PaymentMethod; amount: string }[]>([
  { method: 'dinheiro', amount: centsToInput(props.balance) },
])
const count = ref('1')
const firstDue = ref(addMonths(todayISO(), 1))

// Prévia: o servidor confere a soma com o saldo da OS.
const amounts = computed(() => rows.value.map((r) => parseMoney(r.amount || '0')))
const remaining = computed(() =>
  amounts.value.includes(null) ? null : props.balance - amounts.value.reduce<number>((sum, a) => sum + a!, 0),
)
const installments = computed(() => {
  const n = Number(count.value)
  if (!remaining.value || remaining.value < 0 || !firstDue.value) return []
  if (!Number.isInteger(n) || n < 1 || n > 48 || n > remaining.value) return []
  return splitInstallments(remaining.value, n, firstDue.value)
})
const problem = computed(() => {
  if (remaining.value === null) return 'Valor inválido'
  if (remaining.value < 0) return `Os pagamentos passam do saldo em ${formatMoney(-remaining.value)}`
  if (remaining.value > 0 && props.cashOnly) return `Falta receber ${formatMoney(remaining.value)}`
  if (remaining.value > 0 && !installments.value.length) return 'Informe de 1 a 48 parcelas e o primeiro vencimento'
  return ''
})

function submit() {
  if (problem.value) return
  const payments: PaymentInput[] = rows.value
    .map((r, i) => ({ paymentMethod: r.method, amountCents: amounts.value[i]! }))
    .filter((p) => p.amountCents > 0)
  emit('submit', { payments, installments: installments.value })
}
</script>

<template>
  <ModalDialog title="Entregar veículo" help="os.delivery" @close="emit('close')">
    <form class="space-y-3 text-sm" novalidate @submit.prevent="submit">
      <p>
        Saldo da OS: <strong class="text-lg">{{ formatMoney(balance) }}</strong>
      </p>
      <fieldset class="space-y-2">
        <legend class="mb-1 font-semibold">Recebido agora</legend>
        <div v-for="(row, index) in rows" :key="index" class="flex flex-wrap items-end gap-2">
          <label class="min-w-28 flex-1"
            >Valor (R$)<input v-model="row.amount" inputmode="decimal" class="input"
          /></label>
          <label class="min-w-28 flex-1"
            >Forma de pagamento
            <select v-model="row.method" class="input">
              <option v-for="(label, value) in PAYMENT_LABEL" :key="value" :value="value">{{ label }}</option>
            </select>
          </label>
          <button v-if="rows.length > 1" type="button" class="link-danger pb-2" @click="rows.splice(index, 1)">
            Remover
          </button>
        </div>
        <button
          v-if="rows.length < 10"
          type="button"
          class="link"
          @click="rows.push({ method: 'pix', amount: centsToInput(Math.max(remaining ?? 0, 0)) })"
        >
          Dividir em outra forma
        </button>
      </fieldset>

      <fieldset v-if="!cashOnly && remaining && remaining > 0" class="space-y-2">
        <legend class="mb-1 font-semibold">A receber depois: {{ formatMoney(remaining) }}</legend>
        <div class="flex gap-2">
          <label class="flex-1">Parcelas<input v-model="count" inputmode="numeric" class="input" /></label>
          <label class="flex-1"
            >Primeiro vencimento<input v-model="firstDue" type="date" :min="todayISO()" class="input"
          /></label>
        </div>
        <ul class="muted max-h-40 overflow-y-auto">
          <li v-for="(i, index) in installments" :key="index">
            {{ index + 1 }}/{{ installments.length }} · {{ formatDay(i.dueDate) }} · {{ formatMoney(i.amountCents) }}
          </li>
        </ul>
      </fieldset>

      <p v-if="problem" class="link-danger" role="alert">{{ problem }}</p>
      <div class="flex justify-end gap-2 max-sm:[&>*]:flex-1">
        <button type="button" class="btn" @click="emit('close')">Voltar</button>
        <button class="btn btn-primary" :disabled="busy || !!problem">Confirmar entrega</button>
      </div>
    </form>
  </ModalDialog>
</template>
