<script setup lang="ts">
import { onMounted, reactive, watch } from 'vue'
import { useRoute } from 'vue-router'
import DataState from '@/components/DataState.vue'
import PaginationNav from '@/components/PaginationNav.vue'
import StatusBadge from '@/components/StatusBadge.vue'
import { STATUS_LABEL, TYPE_LABEL } from '@/features/labels'
import { firstPage } from '@/stores/pagedList'
import { useWorkOrderStore } from '@/stores/useWorkOrderStore'
import { formatDate, formatMoney, formatPlate } from '@/utils/format'

const store = useWorkOrderStore()
const route = useRoute()
const param = (name: string) => String(route.query[name] ?? '')
const filters = reactive({
  status: param('status'),
  type: param('type'),
  clientName: param('clientName'),
  plate: param('plate'),
  from: param('from'),
  to: param('to'),
  stale: param('stale') === 'true',
})
const load = () => store.fetch(firstPage(filters))
let timer: ReturnType<typeof setTimeout>
watch(filters, () => {
  clearTimeout(timer)
  timer = setTimeout(load, 300)
})
onMounted(load)
</script>

<template>
  <div>
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <h2 class="text-2xl font-bold">Ordens de Serviço</h2>
      <RouterLink to="/work-orders/new" class="btn btn-primary">Nova OS</RouterLink>
    </div>
    <div class="mb-3 grid gap-2 sm:grid-cols-3 lg:grid-cols-7">
      <label class="text-sm"
        >Status
        <select v-model="filters.status" class="input">
          <option value="">Todos</option>
          <option v-for="(label, value) in STATUS_LABEL" :key="value" :value="value">{{ label }}</option>
        </select>
      </label>
      <label class="text-sm"
        >Tipo
        <select v-model="filters.type" class="input">
          <option value="">Todos</option>
          <option v-for="(label, value) in TYPE_LABEL" :key="value" :value="value">{{ label }}</option>
        </select>
      </label>
      <label class="text-sm">Cliente<input v-model="filters.clientName" class="input" /></label>
      <label class="text-sm">Placa<input v-model="filters.plate" class="input" /></label>
      <label class="text-sm">De<input v-model="filters.from" type="date" class="input" /></label>
      <label class="text-sm">Até<input v-model="filters.to" type="date" class="input" /></label>
      <label class="flex items-center gap-2 self-end pb-2 text-sm">
        <input v-model="filters.stale" type="checkbox" /> Há 7+ dias
      </label>
    </div>
    <DataState :loading="store.loading" :error="store.error" :empty="!store.items.length" emptyText="Nenhuma OS.">
      <div class="card overflow-x-auto !p-0">
        <table class="table">
          <thead>
            <tr>
              <th>#</th>
              <th>Cliente</th>
              <th>Veículo</th>
              <th>Status</th>
              <th>Tipo</th>
              <th>Abertura</th>
              <th>Total</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="o in store.items" :key="o.id">
              <td>
                <RouterLink :to="`/work-orders/${o.id}`" class="link">OS #{{ o.number }}</RouterLink>
              </td>
              <td>{{ o.clientName || '-' }}</td>
              <td>{{ formatPlate(o.vehiclePlate) || o.vehicleName || '-' }}</td>
              <td><StatusBadge :status="o.status" /></td>
              <td>
                {{ TYPE_LABEL[o.type] }} <span v-if="o.expired" class="link-danger whitespace-nowrap">(vencido)</span>
              </td>
              <td>{{ formatDate(o.openedAt) }}</td>
              <td>{{ formatMoney(o.totalCents) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </DataState>
    <PaginationNav :page="store.page" :total="store.meta.total" :loading="store.loading" @go="store.goTo" />
  </div>
</template>
