<script setup lang="ts">
import CrudPage from '@/components/CrudPage.vue'
import type { Field } from '@/components/fields'
import { serviceSchema } from '@/features/schemas'
import { useServiceStore } from '@/stores/useCrudStore'
import type { ServiceItem } from '@/types/models'
import { centsToInput, formatMoney } from '@/utils/format'

const store = useServiceStore()
const fields: Field[] = [
  { key: 'description', label: 'Descrição', required: true, wide: true },
  { key: 'priceCents', label: 'Valor (R$)', inputmode: 'decimal' },
]
const columns = [
  { label: 'Descrição', value: (s: ServiceItem) => s.description, title: true },
  { label: 'Valor', value: (s: ServiceItem) => formatMoney(s.priceCents), numeric: true },
]
const toForm = (s?: ServiceItem) => ({
  description: s?.description ?? '',
  priceCents: s ? centsToInput(s.priceCents) : '',
})
</script>

<template>
  <CrudPage
    title="Serviços"
    singular="serviço"
    :store="store"
    :help="{ page: 'services.page', list: 'services.list' }"
    :columns="columns"
    :fields="fields"
    :schema="serviceSchema"
    :toForm="toForm"
  />
</template>
