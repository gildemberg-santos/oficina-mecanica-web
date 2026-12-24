<script setup lang="ts">
import CrudPage from '@/components/CrudPage.vue'
import type { Field } from '@/components/fields'
import { productGroupSchema } from '@/features/schemas'
import { useProductGroupStore } from '@/stores/useCrudStore'
import type { ProductGroup } from '@/types/models'

const store = useProductGroupStore()
const fields: Field[] = [
  { key: 'name', label: 'Nome', required: true },
  {
    key: 'prefix',
    label: 'Prefixo do SKU',
    required: true,
    hint: 'FIL gera FIL-0001, FIL-0002... Mudar o prefixo não altera SKUs existentes.',
  },
]
const columns = [
  { label: 'Nome', value: (g: ProductGroup) => g.name },
  { label: 'Prefixo do SKU', value: (g: ProductGroup) => g.prefix },
]
const toForm = (g?: ProductGroup) => ({ name: g?.name ?? '', prefix: g?.prefix ?? '' })
</script>

<template>
  <CrudPage
    title="Grupos de produtos"
    singular="grupo"
    :store="store"
    :columns="columns"
    :fields="fields"
    :schema="productGroupSchema"
    :toForm="toForm"
  />
</template>
