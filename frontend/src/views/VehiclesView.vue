<script setup lang="ts">
import { computed, onMounted } from 'vue'
import CrudPage from '@/components/CrudPage.vue'
import type { Field } from '@/components/fields'
import { vehicleSchema } from '@/features/schemas'
import { useClientStore, useVehicleStore } from '@/stores/useCrudStore'
import type { Vehicle } from '@/types/models'
import { formatPlate } from '@/utils/format'

const store = useVehicleStore()
const clients = useClientStore()
onMounted(() => clients.fetch({}))

const fields = computed<Field[]>(() => [
  {
    key: 'clientId',
    label: 'Cliente',
    type: 'select',
    required: true,
    wide: true,
    options: clients.items.map((c) => ({ value: c.id, label: c.name })),
  },
  { key: 'plate', label: 'Placa', help: 'vehicles.plate' },
  { key: 'brand', label: 'Marca' },
  { key: 'model', label: 'Modelo' },
  { key: 'year', label: 'Ano', inputmode: 'numeric' },
  { key: 'color', label: 'Cor' },
  { key: 'mileage', label: 'Quilometragem', inputmode: 'numeric' },
])
const columns = [
  { label: 'Placa', value: (v: Vehicle) => formatPlate(v.plate) || '-' },
  { label: 'Veículo', value: (v: Vehicle) => `${v.brand} ${v.model}`.trim() || '-', title: true },
  { label: 'Cliente', value: (v: Vehicle) => clients.items.find((c) => c.id === v.clientId)?.name ?? '-' },
  { label: 'Ano', value: (v: Vehicle) => String(v.year || '-') },
]
const toForm = (v?: Vehicle) => ({
  clientId: v?.clientId ?? '',
  plate: v?.plate ?? '',
  brand: v?.brand ?? '',
  model: v?.model ?? '',
  year: v?.year ? String(v.year) : '',
  color: v?.color ?? '',
  mileage: v?.mileage ? String(v.mileage) : '',
})
</script>

<template>
  <CrudPage
    title="Veículos"
    singular="veículo"
    :store="store"
    :help="{ page: 'vehicles.page', list: 'vehicles.list' }"
    :columns="columns"
    :fields="fields"
    :schema="vehicleSchema"
    :toForm="toForm"
    :toggle="{ param: 'inShop', label: 'Na oficina' }"
  />
</template>
