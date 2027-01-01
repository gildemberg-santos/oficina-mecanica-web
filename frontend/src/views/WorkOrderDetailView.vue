<script setup lang="ts">
import HelpPopover from '@/components/HelpPopover.vue'
import { computed, onMounted, ref, shallowRef } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppIcon from '@/components/AppIcon.vue'
import ApprovalLinkCard from '@/components/ApprovalLinkCard.vue'
import BudgetApproval from '@/components/BudgetApproval.vue'
import DeliveryDialog from '@/components/DeliveryDialog.vue'
import MessageDialog from '@/components/MessageDialog.vue'
import OrderInspection from '@/components/OrderInspection.vue'
import OrderPayments from '@/components/OrderPayments.vue'
import StatusBadge from '@/components/StatusBadge.vue'
import { useAction } from '@/composables/useAction'
import { withApprovalLink } from '@/features/approvalLink'
import {
  DECISION_LABEL,
  isFinal,
  isPendingBudget,
  ITEM_LABEL,
  STATUS_ACTIONS,
  STATUS_LABEL,
  TYPE_LABEL,
} from '@/features/labels'
import { messageHistory } from '@/features/messages'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/useUiStore'
import { useWorkOrderStore } from '@/stores/useWorkOrderStore'
import type { MessageKind, MessagePreview, SettlementInput, WorkOrderStatus } from '@/types/models'
import { formatDate, formatDay, formatMoney, formatPlate, formatQuantity } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const store = useWorkOrderStore()
const auth = useAuthStore()
const ui = useUiStore()
const { busy, run } = useAction()
const id = String(route.params.id)
const delivering = ref(false)
const order = computed(() => store.current)
const pendingBudget = computed(() => !!order.value && isPendingBudget(order.value))
const actions = computed(() =>
  pendingBudget.value ? [] : STATUS_ACTIONS.filter((a) => order.value && a.from.includes(order.value.status)),
)

onMounted(() => store.open(id))

const change = (status: WorkOrderStatus) => run(() => store.changeStatus(id, status))
// Com saldo a acertar, a entrega pergunta como o cliente vai pagar.
function advance(status: WorkOrderStatus) {
  if (status === 'entregue' && order.value!.balanceCents > 0) delivering.value = true
  else void change(status)
}
async function deliver(settlement: SettlementInput) {
  if (await run(() => store.changeStatus(id, 'entregue', settlement), 'Veículo entregue')) delivering.value = false
}
const approve = (approvedItems: number[], note: string) =>
  run(() => store.approve(id, { approvedItems, note, updatedAt: order.value!.updatedAt }), 'Orçamento aprovado')
async function refuse(note: string) {
  const ok = await ui.confirm({
    title: 'Recusar orçamento',
    message: 'O orçamento será encerrado como cancelado.',
    help: 'os.budget',
  })
  if (ok) await run(() => store.refuse(id, note), 'Orçamento recusado')
}
// A mensagem que dá para enviar agora; o servidor confere de novo.
const messageKind = computed<MessageKind | null>(() => {
  if (!auth.hasFeature('whatsapp')) return null
  if (pendingBudget.value) return order.value!.expired ? null : 'orcamento'
  return order.value?.status === 'pronto' ? 'veiculo_pronto' : null
})
const message = shallowRef<MessagePreview | null>(null)
const openMessage = (kind: MessageKind) =>
  run(async () => {
    const preview = await store.previewMessage(id, kind)
    // Orçamentos antigos, sem validade, não podem ter link. No envio automático o texto é o modelo fixo.
    const linkable = kind === 'orcamento' && auth.hasFeature('approval_link') && preview.url && order.value!.validUntil
    message.value = linkable
      ? withApprovalLink(preview, await store.createApprovalLink(id, preview.updatedAt))
      : preview
  })
const approvalUrl = ref('')
const createLink = () =>
  run(async () => {
    approvalUrl.value = await store.createApprovalLink(id, order.value!.updatedAt)
  })
async function revokeLink() {
  const ok = await ui.confirm({
    title: 'Cancelar link',
    help: 'os.link',
    message: 'Os links já enviados ao cliente deixam de abrir o orçamento.',
  })
  if (ok && (await run(() => store.revokeApprovalLink(id), 'Link cancelado'))) approvalUrl.value = ''
}
async function sendMessage() {
  const preview = message.value!
  const success = preview.channel === 'automatico' ? 'Mensagem aceita pelo WhatsApp' : undefined
  await run(() => store.sendMessage(id, preview), success)
  // Se falhar, a prévia pode estar desatualizada: é preciso abrir de novo.
  message.value = null
}
async function cancel() {
  const paid = order.value!.paidCents
  const message = paid
    ? `O cliente já pagou ${formatMoney(paid)}. O valor fica no caixa; use "Devolver" se for devolvê-lo.`
    : 'Tem certeza que deseja cancelar esta ordem de serviço?'
  if (await ui.confirm({ title: 'Cancelar OS', message, help: 'os.cancel' })) await change('cancelado')
}
async function remove() {
  const ok = await ui.confirm({
    title: 'Excluir OS',
    help: 'os.cancel',
    message: 'A OS sai das listagens. Lançamentos já feitos no caixa são mantidos.',
  })
  if (ok && (await run(() => store.remove(id), 'OS excluída'))) await router.push('/work-orders')
}
const logo = ref<HTMLImageElement>()
async function print() {
  // Espera a logo carregar; se ela falhar, imprime sem.
  await logo.value?.decode().catch(() => {})
  window.print()
}
</script>

<template>
  <p v-if="!order" class="muted">{{ store.error || 'Carregando...' }}</p>
  <article v-else class="space-y-4 print:space-y-3">
    <header
      class="flex flex-wrap items-center justify-between gap-3 print:flex-nowrap print:border-b print:border-gray-400 print:pb-2"
    >
      <img
        v-if="auth.logoUrl"
        ref="logo"
        :src="auth.logoUrl"
        alt="Logo da empresa"
        class="hidden max-h-12 max-w-36 print:block"
      />
      <div class="muted hidden min-w-0 flex-1 text-xs print:block">
        <p class="font-semibold">{{ auth.user?.company?.name }}</p>
        <p>{{ [auth.user?.company?.document, auth.user?.company?.phone].filter(Boolean).join(' · ') }}</p>
        <p>{{ auth.user?.company?.address }}</p>
      </div>
      <div class="print:text-right">
        <h2 class="page-title print:whitespace-nowrap print:text-base">
          <span class="print:hidden">OS #{{ order.number }}</span>
          <span class="hidden print:inline">
            {{ order.type === 'orcamento' ? 'Orçamento' : 'Ordem de Serviço' }} nº {{ order.number }}
          </span>
        </h2>
        <p class="muted text-sm print:hidden">{{ TYPE_LABEL[order.type] }}</p>
        <p class="muted hidden text-xs print:block">{{ STATUS_LABEL[order.status] }}</p>
      </div>
      <div class="no-print flex items-center gap-1">
        <StatusBadge :status="order.status" />
        <HelpPopover topic="os.status" />
      </div>
    </header>

    <div class="no-print grid grid-cols-2 gap-2 sm:flex sm:flex-wrap">
      <button
        v-for="a in actions"
        :key="a.to"
        type="button"
        class="btn btn-primary"
        :class="{ 'max-sm:col-span-2': actions.length === 1 }"
        :disabled="busy"
        @click="advance(a.to)"
      >
        {{ a.label }}
      </button>
      <RouterLink v-if="!isFinal(order.status)" :to="`/work-orders/${id}/edit`" class="btn">
        <AppIcon name="edit" />Editar
      </RouterLink>
      <button v-if="messageKind" type="button" class="btn" :disabled="busy" @click="openMessage(messageKind)">
        <AppIcon name="message" />{{ messageKind === 'orcamento' ? 'Enviar por WhatsApp' : 'Avisar por WhatsApp' }}
      </button>
      <button type="button" class="btn" @click="print"><AppIcon name="print" />Imprimir</button>
      <HelpPopover class="self-center" topic="os.actions" label="O que fazem" />
    </div>

    <!--
      Duas colunas em telas largas. No celular e no papel os blocos formam uma só, e a ordem
      (order-*) põe os dados do cliente antes dos itens.
    -->
    <div class="flex flex-col gap-4 xl:grid xl:grid-cols-[minmax(0,1fr)_22rem] xl:items-start print:gap-3">
      <div class="contents xl:block xl:space-y-4">
        <div class="card order-2 overflow-x-auto !p-0 print:overflow-visible print:border-0">
          <div class="no-print flex justify-end px-2 pt-2">
            <HelpPopover topic="os.items" label="Itens e total" />
          </div>
          <table class="table print-items">
            <thead>
              <tr>
                <th>Descrição</th>
                <th>Tipo</th>
                <th class="num">Qtd</th>
                <th class="num">Valor unit.</th>
                <th class="num">Total</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(item, index) in order.items" :key="index">
                <td class="cell-title">
                  {{ item.description }}<span v-if="item.sku" class="muted block text-xs">{{ item.sku }}</span>
                </td>
                <td data-label="Tipo">{{ ITEM_LABEL[item.type] }}</td>
                <td class="num" data-label="Qtd">{{ formatQuantity(item.quantity) }}</td>
                <td class="num" data-label="Valor unit.">{{ formatMoney(item.unitPriceCents) }}</td>
                <td class="num font-semibold" data-label="Total">{{ formatMoney(item.totalCents) }}</td>
              </tr>
              <tr class="print-total">
                <td colspan="4" class="font-semibold md:text-right">Total geral</td>
                <td class="num font-bold">{{ formatMoney(order.totalCents) }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="order.refusedItems?.length" class="card order-3 text-sm">
          <h3 class="mb-1 font-semibold">Itens recusados pelo cliente</h3>
          <ul>
            <li v-for="(item, index) in order.refusedItems" :key="index">
              {{ item.description }} · {{ formatQuantity(item.quantity) }} × {{ formatMoney(item.unitPriceCents) }} =
              {{ formatMoney(item.totalCents) }}
            </li>
          </ul>
        </div>

        <BudgetApproval
          v-if="pendingBudget"
          :key="order.updatedAt"
          class="no-print order-4"
          :order="order"
          :busy="busy"
          @approve="approve"
          @refuse="refuse"
        />
        <ApprovalLinkCard
          v-if="auth.hasFeature('approval_link') && pendingBudget && !order.expired && order.validUntil"
          class="no-print order-4"
          :link="order.approvalLink"
          :version="order.updatedAt"
          :url="approvalUrl"
          :busy="busy"
          @create="createLink"
          @revoke="revokeLink"
        />
        <p v-if="pendingBudget" class="order-4 hidden pt-10 text-sm print:block">
          Aprovação do cliente: ______________________________ Data: ____/____/______
        </p>

        <div v-if="order.notes" class="card order-6 whitespace-pre-line text-sm">{{ order.notes }}</div>
      </div>
      <div class="contents xl:block xl:space-y-4">
        <div
          class="card order-1 space-y-1.5 text-sm print:space-y-0 print:columns-2 print:border-0 print:p-0 print:text-xs"
        >
          <div class="no-print flex justify-end">
            <HelpPopover topic="os.info" label="Dados da OS" />
          </div>
          <p><strong>Cliente:</strong> {{ order.clientName || 'Cliente não encontrado' }}</p>
          <p>
            <strong>Veículo:</strong>
            {{ [order.vehicleName, formatPlate(order.vehiclePlate)].filter(Boolean).join(' - ') || 'Sem veículo' }}
          </p>
          <p><strong>Quilometragem:</strong> {{ order.mileage }} km</p>
          <p><strong>Abertura:</strong> {{ formatDate(order.openedAt) }}</p>
          <p v-if="order.type === 'orcamento' && order.validUntil">
            <strong>Válido até:</strong> {{ formatDay(order.validUntil) }}
            <span v-if="order.expired" class="link-danger">(vencido)</span>
          </p>
          <p v-if="order.decision">
            <strong>Orçamento:</strong> {{ DECISION_LABEL[order.decision.result] }} em {{ formatDate(order.decision.at)
            }}{{ order.decision.online ? ', pelo cliente no link' : '' }}
            <template v-if="order.decision.note"> ({{ order.decision.note }})</template>
            · Orçado: {{ formatMoney(order.decision.quotedTotalCents) }}
          </p>
          <p v-for="line in messageHistory(order)" :key="line" class="no-print">
            <strong>WhatsApp:</strong> {{ line }}
          </p>
          <p v-if="order.closedAt"><strong>Fechamento:</strong> {{ formatDate(order.closedAt) }}</p>
        </div>
        <OrderPayments v-if="!pendingBudget" class="order-5" :order="order" />
        <OrderInspection class="order-7" :order="order" />
      </div>
    </div>
    <MessageDialog v-if="message" :preview="message" :busy="busy" @send="sendMessage" @close="message = null" />
    <DeliveryDialog
      v-if="delivering"
      :balance="order.balanceCents"
      :cashOnly="!auth.hasFeature('receivables')"
      :busy="busy"
      @submit="deliver"
      @close="delivering = false"
    />

    <div class="no-print flex flex-wrap gap-2 pt-2">
      <button v-if="!isFinal(order.status) && !pendingBudget" type="button" class="btn btn-danger" @click="cancel">
        Cancelar OS
      </button>
      <button v-if="auth.isOwner" type="button" class="btn btn-danger" @click="remove">Excluir</button>
      <HelpPopover
        v-if="auth.isOwner || (!isFinal(order.status) && !pendingBudget)"
        class="self-center"
        topic="os.cancel"
      />
    </div>
    <p class="muted hidden text-center text-xs print:block">Desenvolvido por NextCore · nextcore.dev.br</p>
  </article>
</template>
