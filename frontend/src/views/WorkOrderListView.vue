<script setup lang="ts">
import HelpPopover from '@/components/HelpPopover.vue'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '@/components/AppIcon.vue'
import DataState from '@/components/DataState.vue'
import PageHeader from '@/components/PageHeader.vue'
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
// No celular os filtros ficam recolhidos; o contador avisa que a lista está filtrada.
const filtersOpen = ref(false)
const activeFilters = computed(() => Object.values(filters).filter(Boolean).length)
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
    <PageHeader title="Ordens de Serviço" help="os.list">
      <button
        type="button"
        class="btn md:hidden"
        :aria-expanded="filtersOpen"
        aria-controls="order-filters"
        @click="filtersOpen = !filtersOpen"
      >
        <AppIcon name="filter" />
        Filtros{{ activeFilters ? ` (${activeFilters})` : '' }}
      </button>
      <RouterLink to="/work-orders/new" class="btn btn-primary"><AppIcon name="plus" />Nova OS</RouterLink>
    </PageHeader>
    <div
      id="order-filters"
      class="card mb-4 grid-cols-2 gap-3 md:grid md:grid-cols-4 xl:grid-cols-7"
      :class="filtersOpen ? 'grid' : 'hidden'"
    >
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
      <label class="flex min-h-11 items-center gap-2 self-end text-sm md:min-h-10">
        <input v-model="filters.stale" type="checkbox" /> Há 7+ dias
      </label>
    </div>
    <div class="mb-2 flex flex-wrap justify-end gap-x-4">
      <HelpPopover topic="os.filters" label="Filtros" />
      <HelpPopover topic="os.status" label="Situações e tipos" />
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
              <th class="num">Total</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="o in store.items" :key="o.id">
              <td class="cell-title !col-auto self-center">
                <RouterLink :to="`/work-orders/${o.id}`" class="link row-link max-md:text-base"
                  >OS #{{ o.number }}</RouterLink
                >
              </td>
              <td class="max-md:col-span-2">{{ o.clientName || '-' }}</td>
              <td data-label="Veículo">{{ formatPlate(o.vehiclePlate) || o.vehicleName || '-' }}</td>
              <td class="max-md:-order-1 max-md:justify-self-end"><StatusBadge :status="o.status" /></td>
              <td data-label="Tipo">
                {{ TYPE_LABEL[o.type] }} <span v-if="o.expired" class="link-danger whitespace-nowrap">(vencido)</span>
              </td>
              <td data-label="Abertura">{{ formatDate(o.openedAt) }}</td>
              <td class="num font-semibold" data-label="Total">{{ formatMoney(o.totalCents) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </DataState>
    <PaginationNav :page="store.page" :total="store.meta.total" :loading="store.loading" @go="store.goTo" />
  </div>
</template>
