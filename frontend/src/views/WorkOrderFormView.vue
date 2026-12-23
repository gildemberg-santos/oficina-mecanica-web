<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAction } from '@/composables/useAction'
import { ITEM_LABEL } from '@/features/labels'
import { addItem, previewTotal, toDraft, toPayload, type DraftItem } from '@/features/orderItems'
import { useClientStore, useProductStore, useServiceStore, useVehicleStore } from '@/stores/useCrudStore'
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
const products = useProductStore()
const services = useServiceStore()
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
const productId = ref('')
const serviceId = ref('')
const clientVehicles = computed(() => vehicles.items.filter((v) => v.clientId === form.clientId))

onMounted(async () => {
  await Promise.all([clients.fetch({}), vehicles.fetch({}), products.fetch({}), services.fetch({})])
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

function addProduct() {
  const p = products.items.find((x) => x.id === productId.value)
  if (p) addItem(items.value, 'produto', p.id, p.description, p.salePriceCents)
  productId.value = ''
}
function addService() {
  const s = services.items.find((x) => x.id === serviceId.value)
  if (s) addItem(items.value, 'servico', s.id, s.description, s.priceCents)
  serviceId.value = ''
}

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
  <div class="max-w-3xl">
    <h2 class="mb-4 text-2xl font-bold">{{ id ? 'Editar OS' : 'Nova OS' }}</h2>
    <p v-if="!ready" class="muted">{{ store.error || 'Carregando...' }}</p>
    <form v-else class="space-y-4" @submit.prevent="submit">
      <div class="card grid gap-3 sm:grid-cols-2">
        <label class="text-sm"
          >Cliente *
          <select v-model="form.clientId" name="clientId" class="input" @change="form.vehicleId = ''">
            <option value="">Selecione um cliente</option>
            <option v-for="c in clients.items" :key="c.id" :value="c.id">{{ c.name }}</option>
          </select>
        </label>
        <label class="text-sm"
          >Veículo
          <select v-model="form.vehicleId" name="vehicleId" class="input">
            <option value="">Sem veículo</option>
            <option v-for="v in clientVehicles" :key="v.id" :value="v.id">
              {{ v.brand }} {{ v.model }} - {{ formatPlate(v.plate) }}
            </option>
          </select>
        </label>
        <label class="text-sm"
          >Tipo
          <select v-model="form.type" name="type" class="input" :disabled="typeLocked">
            <option value="servico">Serviço</option>
            <option value="orcamento">Orçamento</option>
          </select>
        </label>
        <label class="text-sm">Quilometragem<input v-model="form.mileage" inputmode="numeric" class="input" /></label>
        <label v-if="form.type === 'orcamento' && budgetOpen" class="text-sm"
          >Válido até
          <input v-model="form.validUntil" name="validUntil" type="date" :min="todayISO()" class="input" />
        </label>
        <label class="text-sm sm:col-span-2">Observações<textarea v-model="form.notes" class="input" rows="3" /></label>
      </div>

      <div class="card space-y-3">
        <h3 class="font-semibold">Itens</h3>
        <div class="grid gap-2 sm:grid-cols-2">
          <label class="text-sm"
            >Adicionar peça
            <select v-model="productId" name="product" class="input" @change="addProduct">
              <option value="">Escolha...</option>
              <option v-for="p in products.items" :key="p.id" :value="p.id">
                {{ p.description }} ({{ formatMoney(p.salePriceCents) }})
              </option>
            </select>
          </label>
          <label class="text-sm"
            >Adicionar serviço
            <select v-model="serviceId" name="service" class="input" @change="addService">
              <option value="">Escolha...</option>
              <option v-for="s in services.items" :key="s.id" :value="s.id">
                {{ s.description }} ({{ formatMoney(s.priceCents) }})
              </option>
            </select>
          </label>
        </div>
        <p v-if="!items.length" class="muted text-sm">Nenhum item adicionado.</p>
        <div v-for="(item, index) in items" :key="item.type + item.refId" class="flex flex-wrap items-end gap-2">
          <div class="min-w-40 flex-1 text-sm">
            {{ item.description }} <span class="muted">({{ ITEM_LABEL[item.type] }})</span>
          </div>
          <label class="w-24 text-xs">Qtd<input v-model="item.quantity" inputmode="decimal" class="input" /></label>
          <label class="w-32 text-xs"
            >Valor unit. (R$)<input v-model="item.price" inputmode="decimal" class="input"
          /></label>
          <button type="button" class="link-danger pb-2" @click="items.splice(index, 1)">Remover</button>
        </div>
        <div class="text-right font-semibold">Total previsto: {{ formatMoney(previewTotal(items)) }}</div>
      </div>

      <div class="flex justify-end gap-2">
        <button type="button" class="btn" @click="router.back()">Cancelar</button>
        <button class="btn btn-primary" :disabled="busy">Salvar OS</button>
      </div>
    </form>
  </div>
</template>
