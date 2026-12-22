<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import StatusBadge from '@/components/StatusBadge.vue'
import { useAction } from '@/composables/useAction'
import { isFinal, ITEM_LABEL, PAYMENT_LABEL, STATUS_ACTIONS, TYPE_LABEL } from '@/features/labels'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/useUiStore'
import { useWorkOrderStore } from '@/stores/useWorkOrderStore'
import type { PaymentMethod, WorkOrderStatus } from '@/types/models'
import { formatDate, formatMoney, formatPlate, formatQuantity } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const store = useWorkOrderStore()
const auth = useAuthStore()
const ui = useUiStore()
const { busy, run } = useAction()
const id = String(route.params.id)
const paymentMethod = ref<PaymentMethod>('dinheiro')
const order = computed(() => store.current)
const actions = computed(() => STATUS_ACTIONS.filter((a) => order.value && a.from.includes(order.value.status)))

onMounted(() => store.open(id))

const change = (status: WorkOrderStatus) => run(() => store.changeStatus(id, status, paymentMethod.value))
async function cancel() {
  if (await ui.confirm({ title: 'Cancelar OS', message: 'Tem certeza que deseja cancelar esta ordem de serviço?' }))
    await change('cancelado')
}
async function remove() {
  const ok = await ui.confirm({
    title: 'Excluir OS',
    message: 'A OS sai das listagens. Lançamentos já feitos no caixa são mantidos.',
  })
  if (ok && (await run(() => store.remove(id), 'OS excluída'))) await router.push('/work-orders')
}
const print = () => window.print()
</script>

<template>
  <p v-if="!order" class="muted">{{ store.error || 'Carregando...' }}</p>
  <article v-else class="max-w-3xl space-y-4">
    <header class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <div class="muted hidden text-sm print:block">
          <p class="font-semibold">{{ auth.user?.company?.name }}</p>
          <p>
            {{
              [auth.user?.company?.document, auth.user?.company?.phone, auth.user?.company?.address]
                .filter(Boolean)
                .join(' · ')
            }}
          </p>
          <p>Ordem de Serviço</p>
        </div>
        <h2 class="text-2xl font-bold">OS #{{ order.number }}</h2>
        <p class="muted text-sm">{{ TYPE_LABEL[order.type] }}</p>
      </div>
      <StatusBadge :status="order.status" />
    </header>

    <div class="card text-sm">
      <p><strong>Cliente:</strong> {{ order.clientName || 'Cliente não encontrado' }}</p>
      <p>
        <strong>Veículo:</strong>
        {{ [order.vehicleName, formatPlate(order.vehiclePlate)].filter(Boolean).join(' - ') || 'Sem veículo' }}
      </p>
      <p><strong>Quilometragem:</strong> {{ order.mileage }} km</p>
      <p><strong>Abertura:</strong> {{ formatDate(order.openedAt) }}</p>
      <p v-if="order.closedAt"><strong>Fechamento:</strong> {{ formatDate(order.closedAt) }}</p>
    </div>

    <div class="card overflow-x-auto !p-0">
      <table class="table">
        <thead>
          <tr>
            <th>Descrição</th>
            <th>Tipo</th>
            <th>Qtd</th>
            <th>Valor unit.</th>
            <th>Total</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(item, index) in order.items" :key="index">
            <td>{{ item.description }}</td>
            <td>{{ ITEM_LABEL[item.type] }}</td>
            <td>{{ formatQuantity(item.quantity) }}</td>
            <td>{{ formatMoney(item.unitPriceCents) }}</td>
            <td>{{ formatMoney(item.totalCents) }}</td>
          </tr>
          <tr>
            <td colspan="4" class="text-right font-semibold">Total geral</td>
            <td class="font-bold">{{ formatMoney(order.totalCents) }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="order.notes" class="card whitespace-pre-line text-sm">{{ order.notes }}</div>

    <div class="no-print flex flex-wrap items-end gap-2">
      <label v-if="order.status === 'pronto'" class="text-sm"
        >Forma de pagamento
        <select v-model="paymentMethod" class="input">
          <option v-for="(label, value) in PAYMENT_LABEL" :key="value" :value="value">{{ label }}</option>
        </select>
      </label>
      <button
        v-for="a in actions"
        :key="a.to"
        type="button"
        class="btn btn-primary"
        :disabled="busy"
        @click="change(a.to)"
      >
        {{ a.label }}
      </button>
      <RouterLink v-if="!isFinal(order.status)" :to="`/work-orders/${id}/edit`" class="btn">Editar</RouterLink>
      <button type="button" class="btn" @click="print">Imprimir</button>
      <button v-if="!isFinal(order.status)" type="button" class="btn btn-danger" @click="cancel">Cancelar OS</button>
      <button v-if="auth.isOwner" type="button" class="btn btn-danger" @click="remove">Excluir</button>
    </div>
  </article>
</template>
