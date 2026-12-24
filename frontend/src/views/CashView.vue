<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import FormModal from '@/components/FormModal.vue'
import ModalDialog from '@/components/ModalDialog.vue'
import type { Field } from '@/components/fields'
import CashByMethod from '@/components/CashByMethod.vue'
import MovementTable from '@/components/MovementTable.vue'
import PaginationNav from '@/components/PaginationNav.vue'
import { useAction } from '@/composables/useAction'
import { CASH_CATEGORIES, PAYMENT_LABEL, PAYMENT_OPTIONS } from '@/features/labels'
import { closeCashSchema, movementSchema } from '@/features/schemas'
import { useAuthStore } from '@/stores/auth'
import { useCashStore } from '@/stores/useCashStore'
import { useUiStore } from '@/stores/useUiStore'
import type { CashDetail, CashMovement, MovementInput, MovementType, PaymentMethod } from '@/types/models'
import { centsToInput, formatDate, formatMoney, parseMoney } from '@/utils/format'

const store = useCashStore()
const auth = useAuthStore()
const ui = useUiStore()
const { busy, run } = useAction()

const tab = ref<'current' | 'history'>('current')
const filter = ref<'' | MovementType>('')
const opening = ref('0,00')
const editing = ref<{ movement: CashMovement | null } | null>(null)
const picking = ref(false)
const picked = ref<string[]>([])
const pickedMethod = ref<PaymentMethod>('dinheiro')

const movements = computed(() => store.current?.movements.filter((m) => !filter.value || m.type === filter.value) ?? [])

const fields: Field[] = [
  {
    key: 'type',
    label: 'Tipo',
    type: 'select',
    options: [
      { value: 'entrada', label: 'Entrada' },
      { value: 'saida', label: 'Saída' },
    ],
  },
  {
    key: 'category',
    label: 'Categoria',
    type: 'select',
    options: CASH_CATEGORIES.map((c) => ({ value: c, label: c })),
  },
  { key: 'description', label: 'Descrição', required: true, wide: true },
  { key: 'amountCents', label: 'Valor (R$)', inputmode: 'decimal', required: true },
  {
    key: 'paymentMethod',
    label: 'Forma de pagamento',
    type: 'select',
    options: PAYMENT_OPTIONS,
  },
]
const initial = computed(() => {
  const m = editing.value?.movement
  return {
    type: m?.type ?? 'entrada',
    category: m?.category ?? CASH_CATEGORIES[0],
    description: m?.description ?? '',
    amountCents: m ? centsToInput(m.amountCents) : '',
    paymentMethod: m?.paymentMethod ?? 'dinheiro',
  }
})

onMounted(store.load)

async function openCash() {
  const cents = parseMoney(opening.value || '0')
  if (cents === null) return ui.notify('Saldo inicial inválido', true)
  await run(() => store.open(cents), 'Caixa aberto')
}
// Guarda o caixa ao abrir o formulário: após fechar, store.current já é nulo.
const closing = ref<CashDetail | null>(null)
const closeFields = computed<Field[]>(() => [
  {
    key: 'countedCashCents',
    label: `Dinheiro contado na gaveta (esperado: ${formatMoney(closing.value?.summary.drawerCents ?? 0)})`,
    inputmode: 'decimal',
    required: true,
    wide: true,
  },
])
const closeCash = (value: unknown) =>
  store.close(closing.value!.register.id, (value as { countedCashCents: number }).countedCashCents)
async function removeRegister(id: string) {
  const ok = await ui.confirm({
    title: 'Excluir caixa',
    message: 'O caixa e todos os seus movimentos serão apagados. Os valores ficam apenas na auditoria.',
    phrase: 'EXCLUIR',
  })
  if (ok && (await run(() => store.remove(id), 'Caixa excluído'))) store.selected = null
}
async function removeMovement(id: string) {
  if (
    await ui.confirm({
      title: 'Excluir movimento',
      message: 'Se for pagamento de OS, o valor volta a ficar em aberto. Esta ação não pode ser desfeita.',
    })
  )
    await run(() => store.removeMovement(id), 'Movimento excluído')
}
async function openPending() {
  picked.value = []
  if (await run(store.loadPending)) picking.value = true
}
async function launch(registerId: string) {
  if (await run(() => store.launch(registerId, picked.value, pickedMethod.value), 'OS lançadas no caixa'))
    picking.value = false
}
</script>

<template>
  <div>
    <h2 class="mb-4 text-2xl font-bold">Caixa</h2>
    <div class="mb-4 flex gap-2" role="tablist">
      <button
        type="button"
        role="tab"
        class="btn"
        :class="{ 'btn-primary': tab === 'current' }"
        :aria-selected="tab === 'current'"
        @click="tab = 'current'"
      >
        Caixa atual
      </button>
      <button
        type="button"
        role="tab"
        class="btn"
        :class="{ 'btn-primary': tab === 'history' }"
        :aria-selected="tab === 'history'"
        @click="tab = 'history'"
      >
        Histórico
      </button>
    </div>
    <p v-if="store.loading && !store.current" class="muted">Carregando...</p>
    <p v-else-if="store.error" class="link-danger" role="alert">{{ store.error }}</p>

    <template v-else-if="tab === 'current'">
      <form v-if="!store.current" class="card max-w-md space-y-3" @submit.prevent="openCash">
        <h3 class="font-semibold">Caixa fechado</h3>
        <label class="block text-sm"
          >Saldo inicial (R$)<input v-model="opening" name="opening" inputmode="decimal" class="input"
        /></label>
        <button class="btn btn-primary" :disabled="busy">Abrir caixa</button>
      </form>
      <div v-else class="space-y-4">
        <div class="card grid gap-3 sm:grid-cols-4">
          <div>
            <div class="muted text-sm">Saldo inicial</div>
            <div class="font-semibold">{{ formatMoney(store.current.register.openingBalanceCents) }}</div>
          </div>
          <div>
            <div class="muted text-sm">Entradas</div>
            <div class="font-semibold">{{ formatMoney(store.current.summary.entriesCents) }}</div>
          </div>
          <div>
            <div class="muted text-sm">Saídas</div>
            <div class="font-semibold">{{ formatMoney(store.current.summary.exitsCents) }}</div>
          </div>
          <div>
            <div class="muted text-sm">Saldo atual</div>
            <div class="text-lg font-bold" data-testid="balance">
              {{ formatMoney(store.current.summary.balanceCents) }}
            </div>
          </div>
          <CashByMethod class="sm:col-span-4" :summary="store.current.summary" />
          <p class="muted text-xs sm:col-span-4">Aberto em {{ formatDate(store.current.register.openedAt) }}</p>
        </div>
        <div class="flex flex-wrap gap-2">
          <button type="button" class="btn btn-primary" @click="editing = { movement: null }">Novo movimento</button>
          <button type="button" class="btn" @click="openPending">OS finalizadas</button>
          <button type="button" class="btn btn-danger" @click="closing = store.current">Fechar caixa</button>
          <select v-model="filter" class="input !w-auto" aria-label="Filtrar movimentos">
            <option value="">Todos</option>
            <option value="entrada">Entradas</option>
            <option value="saida">Saídas</option>
          </select>
        </div>
        <MovementTable
          :movements="movements"
          :editable="auth.isOwner"
          @edit="(m) => (editing = { movement: m })"
          @remove="removeMovement"
        />
      </div>
    </template>

    <template v-else>
      <p v-if="!store.closed.length" class="muted">Nenhum caixa fechado.</p>
      <div v-else class="card overflow-x-auto !p-0">
        <table class="table">
          <thead>
            <tr>
              <th>Abertura</th>
              <th>Fechamento</th>
              <th>Saldo inicial</th>
              <th>Saldo final</th>
              <th>Diferença na gaveta</th>
              <th>Ações</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in store.closed" :key="c.id">
              <td>{{ formatDate(c.openedAt) }}</td>
              <td>{{ formatDate(c.closedAt) }}</td>
              <td>{{ formatMoney(c.openingBalanceCents) }}</td>
              <td>{{ formatMoney(c.closingBalanceCents) }}</td>
              <td :class="{ 'link-danger': c.differenceCents }">
                {{ c.differenceCents === undefined ? '-' : formatMoney(c.differenceCents) }}
              </td>
              <td class="space-x-3 whitespace-nowrap">
                <button type="button" class="link" @click="run(() => store.select(c.id))">Ver movimentos</button>
                <button v-if="auth.isOwner" type="button" class="link-danger" @click="removeRegister(c.id)">
                  Excluir
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <PaginationNav
        :page="store.closedPage"
        :total="store.closedMeta.total"
        :loading="store.closedLoading"
        @go="store.goToClosed"
      />
      <ModalDialog v-if="store.selected" title="Movimentos do caixa" @close="store.selected = null">
        <CashByMethod class="mb-3" :summary="store.selected.summary" />
        <MovementTable :movements="store.selected.movements" :editable="false" />
      </ModalDialog>
    </template>

    <FormModal
      v-if="editing && store.current"
      :title="editing.movement ? 'Editar movimento' : 'Novo movimento'"
      :fields="fields"
      :schema="movementSchema"
      :initial="initial"
      :submit="(v) => store.saveMovement(store.current!.register.id, editing!.movement?.id ?? null, v as MovementInput)"
      @close="editing = null"
    />

    <FormModal
      v-if="closing"
      title="Fechar caixa"
      :fields="closeFields"
      :schema="closeCashSchema"
      :initial="{ countedCashCents: '' }"
      :submit="closeCash"
      submitLabel="Fechar caixa"
      @close="closing = null"
    />

    <ModalDialog v-if="picking && store.current" title="OS entregues com valor sem lançamento" @close="picking = false">
      <p v-if="!store.pending.length" class="muted">Nenhuma OS finalizada pendente.</p>
      <template v-else>
        <label v-for="o in store.pending" :key="o.id" class="flex items-center gap-2 py-1 text-sm">
          <input v-model="picked" type="checkbox" :value="o.id" />
          <span class="flex-1">OS #{{ o.number }} · {{ o.clientName }}</span>
          <strong>{{ formatMoney(o.uncoveredCents) }}</strong>
        </label>
        <label class="mt-3 block text-sm"
          >Forma de pagamento
          <select v-model="pickedMethod" class="input">
            <option v-for="(label, value) in PAYMENT_LABEL" :key="value" :value="value">{{ label }}</option>
          </select>
        </label>
        <button
          type="button"
          class="btn btn-primary mt-3"
          :disabled="busy || !picked.length"
          @click="launch(store.current.register.id)"
        >
          Lançar {{ picked.length }} OS
        </button>
      </template>
    </ModalDialog>
  </div>
</template>
