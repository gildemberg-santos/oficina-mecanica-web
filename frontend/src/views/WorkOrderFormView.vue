<script setup lang="ts">
import HelpPopover from '@/components/HelpPopover.vue'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import ItemSearch from '@/components/ItemSearch.vue'
import { useAction } from '@/composables/useAction'
import { ITEM_LABEL } from '@/features/labels'
import { addItem, previewTotal, toDraft, toPayload, type DraftItem } from '@/features/orderItems'
import { useClientStore, useVehicleStore } from '@/stores/useCrudStore'
import { useUiStore } from '@/stores/useUiStore'
import { useWorkOrderStore } from '@/stores/useWorkOrderStore'
import type { WorkOrderType } from '@/types/models'
import { formatMoney, formatPlate, todayISO } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const ui = useUiStore()
const store = useWorkOrderStore()
const clients = useClientStore()
const vehicles = useVehicleStore()
const { busy, run } = useAction()

const id = route.params.id ? String(route.params.id) : null
const ready = ref(!id)
const form = reactive({
  clientId: '',
  vehicleId: '',
  type: 'servico' as WorkOrderType,
  mileage: '',
  notes: '',
  validUntil: '',
})
// Orçamento só vira serviço pela aprovação; depois de iniciada, a OS não volta a ser orçamento.
const typeLocked = ref(false)
const budgetOpen = ref(true)
const inTenDays = todayISO(new Date(Date.now() + 10 * 24 * 60 * 60 * 1000))
const items = ref<DraftItem[]>([])
const clientVehicles = computed(() => vehicles.items.filter((v) => v.clientId === form.clientId))

onMounted(async () => {
  await Promise.all([clients.fetch({}), vehicles.fetch({})])
  if (!id) {
    form.validUntil = inTenDays
    return
  }
  await store.open(id)
  const o = store.current
  if (!o) return
  Object.assign(form, {
    clientId: o.clientId,
    vehicleId: o.vehicleId,
    type: o.type,
    mileage: o.mileage ? String(o.mileage) : '',
    notes: o.notes,
    validUntil: o.validUntil ?? '',
  })
  budgetOpen.value = o.status === 'aberto'
  typeLocked.value = o.type === 'orcamento' || !budgetOpen.value || !!o.decision
  items.value = o.items.map(toDraft)
  ready.value = true
})

async function submit() {
  const payload = toPayload(items.value)
  if (!form.clientId) return ui.notify('Selecione o cliente', true)
  if (!payload?.length) return ui.notify('Adicione ao menos um item com quantidade e valor válidos', true)
  await run(async () => {
    const saved = await store.save(id, { ...form, mileage: Number(form.mileage) || 0, items: payload })
    await router.push(`/work-orders/${saved!.id}`)
  }, 'OS salva')
}
</script>

<template>
  <div class="mx-auto max-w-4xl">
    <h2 class="page-title mb-4">{{ id ? 'Editar OS' : 'Nova OS' }}</h2>
    <p v-if="!ready" class="muted">{{ store.error || 'Carregando...' }}</p>
    <form v-else class="space-y-4" @submit.prevent="submit">
      <div class="card grid gap-4 sm:grid-cols-2">
        <div class="with-help">
          <label class="text-sm font-medium"
            >Cliente *
            <select v-model="form.clientId" name="clientId" class="input" @change="form.vehicleId = ''">
              <option value="">Selecione um cliente</option>
              <option v-for="c in clients.items" :key="c.id" :value="c.id">{{ c.name }}</option>
            </select>
          </label>
          <HelpPopover topic="os.form.client" />
        </div>
        <label class="text-sm font-medium"
          >Veículo
          <select v-model="form.vehicleId" name="vehicleId" class="input">
            <option value="">Sem veículo</option>
            <option v-for="v in clientVehicles" :key="v.id" :value="v.id">
              {{ v.brand }} {{ v.model }} - {{ formatPlate(v.plate) }}
            </option>
          </select>
        </label>
        <div class="with-help">
          <label class="text-sm font-medium"
            >Tipo
            <select v-model="form.type" name="type" class="input" :disabled="typeLocked">
              <option value="servico">Serviço</option>
              <option value="orcamento">Orçamento</option>
            </select>
          </label>
          <HelpPopover topic="os.form.type" />
        </div>
        <div class="with-help">
          <label class="text-sm font-medium"
            >Quilometragem<input v-model="form.mileage" inputmode="numeric" class="input"
          /></label>
          <HelpPopover topic="os.form.mileage" />
        </div>
        <div v-if="form.type === 'orcamento' && budgetOpen" class="with-help">
          <label class="text-sm font-medium"
            >Válido até
            <input v-model="form.validUntil" name="validUntil" type="date" :min="todayISO()" class="input" />
          </label>
          <HelpPopover topic="os.form.validity" />
        </div>
        <div class="with-help sm:col-span-2">
          <label class="block text-sm font-medium"
            >Observações<textarea v-model="form.notes" class="input" rows="3" />
          </label>
          <HelpPopover topic="os.form.notes" />
        </div>
      </div>

      <div class="card space-y-3">
        <h3 class="font-semibold">Itens</h3>
        <ItemSearch @select="(item) => addItem(items, item)" />
        <p v-if="!items.length" class="muted text-sm">Nenhum item adicionado.</p>
        <div
          v-for="(item, index) in items"
          :key="item.type + item.refId"
          class="grid grid-cols-2 items-end gap-3 border-t pt-3 sm:grid-cols-[1fr_6rem_8rem_auto]"
          style="border-color: var(--color-border)"
        >
          <div class="min-w-0 text-sm max-sm:col-span-2 sm:self-center">
            {{ item.description }}
            <span class="muted">({{ [ITEM_LABEL[item.type], item.sku].filter(Boolean).join(' · ') }})</span>
          </div>
          <label class="text-xs">Qtd<input v-model="item.quantity" inputmode="decimal" class="input" /></label>
          <label class="text-xs"
            >Valor unit. (R$)<input v-model="item.price" inputmode="decimal" class="input"
          /></label>
          <button
            type="button"
            class="link-danger min-h-11 max-sm:col-span-2 md:min-h-10"
            @click="items.splice(index, 1)"
          >
            Remover
          </button>
        </div>
      </div>

      <!-- Total e salvar sempre à vista, mesmo com muitos itens. -->
      <div
        class="card sticky bottom-[calc(var(--tabbar)+0.75rem)] z-10 flex flex-wrap items-center justify-end gap-2 !py-3 shadow-lg"
      >
        <div class="mr-auto text-sm max-sm:w-full">
          Total previsto: <strong class="text-lg tabular-nums">{{ formatMoney(previewTotal(items)) }}</strong>
        </div>
        <HelpPopover topic="os.form.save" />
        <button type="button" class="btn max-sm:flex-1" @click="router.back()">Cancelar</button>
        <button class="btn btn-primary max-sm:flex-1" :disabled="busy">Salvar OS</button>
      </div>
    </form>
  </div>
</template>
