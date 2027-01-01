<script setup lang="ts">
import HelpPopover from './HelpPopover.vue'
import { computed, ref } from 'vue'
import { isFinal, PAYMENT_LABEL, PAYMENT_OPTIONS, RECEIVABLE_LABEL } from '@/features/labels'
import { paymentSchema } from '@/features/schemas'
import { useAuthStore } from '@/stores/auth'
import { useWorkOrderStore } from '@/stores/useWorkOrderStore'
import type { PaymentInput, WorkOrder } from '@/types/models'
import { centsToInput, formatDate, formatDay, formatMoney } from '@/utils/format'
import type { Field } from './fields'
import FormModal from './FormModal.vue'

const props = defineProps<{ order: WorkOrder }>()
const store = useWorkOrderStore()
const auth = useAuthStore()
/** Com Contas a receber desligada, o menu some; o que ainda é devido se recebe por aqui. */
const owed = computed(
  () => !auth.hasFeature('receivables') && !!props.order.receivables?.some((r) => r.balanceCents > 0),
)
const form = ref<'pay' | 'refund' | null>(null)
const canPay = computed(() => !isFinal(props.order.status) && props.order.balanceCents > 0)
const canRefund = computed(() => props.order.status !== 'entregue' && props.order.paidCents > 0)
const visible = computed(
  () =>
    canPay.value ||
    !!props.order.payments?.length ||
    !!props.order.receivables?.length ||
    canRefund.value ||
    props.order.uncoveredCents > 0,
)
const fields: Field[] = [
  { key: 'amountCents', label: 'Valor (R$)', inputmode: 'decimal', required: true },
  { key: 'paymentMethod', label: 'Forma de pagamento', type: 'select', options: PAYMENT_OPTIONS },
]
const submit = (value: unknown) => store[form.value!](props.order.id, value as PaymentInput)
</script>

<template>
  <section v-if="visible" class="card space-y-2 text-sm print:break-inside-avoid" aria-labelledby="payments-title">
    <div class="flex items-center justify-between gap-2">
      <h3 id="payments-title" class="font-semibold">Pagamentos</h3>
      <HelpPopover topic="os.payments" />
    </div>
    <p class="print:text-base">
      Pago: <strong>{{ formatMoney(order.paidCents) }}</strong>
      <template v-if="order.status !== 'cancelado'">
        · Saldo: <strong data-testid="order-balance">{{ formatMoney(order.balanceCents) }}</strong>
      </template>
    </p>
    <ul v-if="order.payments?.length">
      <li v-for="p in order.payments" :key="p.id">
        {{ formatDate(p.createdAt) }} · {{ PAYMENT_LABEL[p.paymentMethod] }} ·
        {{ p.type === 'saida' ? 'Devolução de ' : '' }}{{ formatMoney(p.amountCents) }}
      </li>
    </ul>
    <template v-if="order.receivables?.length">
      <h4 class="font-medium">Parcelas</h4>
      <ul>
        <li v-for="r in order.receivables" :key="r.id">
          {{ r.installment }}/{{ r.count }} · {{ formatDay(r.dueDate) }} · {{ formatMoney(r.amountCents) }} ·
          <span :class="{ 'link-danger': r.status === 'vencida' }">{{ RECEIVABLE_LABEL[r.status] }}</span>
          <template v-if="r.receivedCents && r.balanceCents"> (falta {{ formatMoney(r.balanceCents) }})</template>
        </li>
      </ul>
      <RouterLink v-if="owed" to="/receivables" class="link no-print">Receber parcelas</RouterLink>
    </template>
    <p v-if="order.status === 'entregue' && order.uncoveredCents > 0" class="link-danger no-print">
      {{ formatMoney(order.uncoveredCents) }} sem lançamento. Receba em Caixa, "OS finalizadas".
    </p>
    <div class="no-print flex flex-wrap gap-2">
      <button v-if="canPay" type="button" class="btn" @click="form = 'pay'">Registrar sinal</button>
      <button v-if="canRefund" type="button" class="btn" @click="form = 'refund'">Devolver</button>
    </div>
    <FormModal
      v-if="form"
      :title="form === 'pay' ? 'Registrar sinal' : 'Devolver ao cliente'"
      :fields="fields"
      :schema="paymentSchema"
      :initial="{ amountCents: form === 'pay' ? '' : centsToInput(order.paidCents), paymentMethod: 'dinheiro' }"
      :submit="submit"
      :submitLabel="form === 'pay' ? 'Registrar' : 'Devolver'"
      help="os.payments.form"
      @close="form = null"
    />
  </section>
</template>
