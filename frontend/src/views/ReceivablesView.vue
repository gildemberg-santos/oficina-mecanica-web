<script setup lang="ts">
import HelpPopover from '@/components/HelpPopover.vue'
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import DataState from '@/components/DataState.vue'
import type { Field } from '@/components/fields'
import FormModal from '@/components/FormModal.vue'
import PageHeader from '@/components/PageHeader.vue'
import PaginationNav from '@/components/PaginationNav.vue'
import { PAYMENT_OPTIONS, RECEIVABLE_LABEL } from '@/features/labels'
import { dueDateSchema, paymentSchema } from '@/features/schemas'
import { firstPage } from '@/stores/pagedList'
import { useReceivableStore } from '@/stores/useReceivableStore'
import type { PaymentInput, Receivable, ReceivableStatus } from '@/types/models'
import { centsToInput, formatDay, formatMoney } from '@/utils/format'

const store = useReceivableStore()
const route = useRoute()
const filters = reactive({ status: String(route.query.status ?? 'pendente'), clientName: '' })
const tone: Record<ReceivableStatus, string> = {
  aberta: 'var(--link)',
  vencida: 'var(--color-danger)',
  paga: 'var(--color-success)',
}
const receiving = ref<Receivable | null>(null)
const moving = ref<Receivable | null>(null)

let timer: ReturnType<typeof setTimeout>
watch(filters, () => {
  clearTimeout(timer)
  timer = setTimeout(() => store.fetch(firstPage(filters)), 300)
})
onMounted(() => store.fetch(firstPage(filters)))

const payFields: Field[] = [
  { key: 'amountCents', label: 'Valor (R$)', inputmode: 'decimal', required: true },
  { key: 'paymentMethod', label: 'Forma de pagamento', type: 'select', options: PAYMENT_OPTIONS },
]
const dueFields: Field[] = [{ key: 'dueDate', label: 'Novo vencimento', type: 'date', required: true }]
const reschedule = (value: unknown) => store.reschedule(moving.value!.id, (value as { dueDate: string }).dueDate)
</script>

<template>
  <div>
    <PageHeader title="Contas a receber" help="receivables.filters" />
    <div class="card mb-4 grid grid-cols-2 items-end gap-3 md:grid-cols-4">
      <label class="text-sm"
        >Situação
        <select v-model="filters.status" class="input">
          <option value="pendente">Pendentes</option>
          <option value="vencida">Vencidas</option>
          <option value="paga">Pagas</option>
          <option value="">Todas</option>
        </select>
      </label>
      <label class="text-sm">Cliente<input v-model="filters.clientName" class="input" /></label>
      <p class="col-span-2 text-sm md:text-right">
        <span class="muted">Total a receber:</span>
        <strong class="ml-1 text-lg tabular-nums md:ml-0 md:block md:text-xl">{{
          formatMoney(store.meta.balanceCents ?? 0)
        }}</strong>
      </p>
    </div>
    <div class="mb-2 flex justify-end">
      <HelpPopover topic="receivables.list" label="Situações e botões" />
    </div>
    <DataState :loading="store.loading" :error="store.error" :empty="!store.items.length" emptyText="Nenhuma parcela.">
      <div class="card overflow-x-auto !p-0">
        <table class="table">
          <thead>
            <tr>
              <th>Vencimento</th>
              <th>Cliente</th>
              <th>OS</th>
              <th>Parcela</th>
              <th class="num">Valor</th>
              <th class="num">Saldo</th>
              <th>Situação</th>
              <th>Ações</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in store.items" :key="r.id">
              <td data-label="Vencimento">{{ formatDay(r.dueDate) }}</td>
              <td class="cell-title">{{ r.clientName || '-' }}</td>
              <td data-label="OS">
                <RouterLink :to="`/work-orders/${r.workOrderId}`" class="link">OS #{{ r.orderNumber }}</RouterLink>
              </td>
              <td data-label="Parcela">{{ r.installment }}/{{ r.count }}</td>
              <td class="num" data-label="Valor">{{ formatMoney(r.amountCents) }}</td>
              <td class="num font-semibold" data-label="Saldo">{{ formatMoney(r.balanceCents) }}</td>
              <td data-label="Situação">
                <span class="badge" :style="{ '--tone': tone[r.status] }">{{ RECEIVABLE_LABEL[r.status] }}</span>
              </td>
              <td class="cell-actions">
                <template v-if="r.status !== 'paga'">
                  <button type="button" class="link" @click="receiving = r">Receber</button>
                  <button type="button" class="link" @click="moving = r">Reagendar</button>
                </template>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </DataState>
    <PaginationNav :page="store.page" :total="store.meta.total" :loading="store.loading" @go="store.goTo" />
    <FormModal
      v-if="receiving"
      :title="`Receber parcela ${receiving.installment}/${receiving.count} da OS #${receiving.orderNumber}`"
      :fields="payFields"
      :schema="paymentSchema"
      :initial="{ amountCents: centsToInput(receiving.balanceCents), paymentMethod: 'dinheiro' }"
      :submit="(v) => store.receive(receiving!.id, v as PaymentInput)"
      submitLabel="Receber"
      help="os.payments.form"
      @close="receiving = null"
    />
    <FormModal
      v-if="moving"
      title="Mudar vencimento"
      :fields="dueFields"
      :schema="dueDateSchema"
      help="receivables.list"
      :initial="{ dueDate: moving.dueDate }"
      :submit="reschedule"
      @close="moving = null"
    />
  </div>
</template>
