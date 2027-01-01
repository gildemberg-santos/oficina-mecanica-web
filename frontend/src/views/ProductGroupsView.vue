<script setup lang="ts">
import { computed, watch } from 'vue'
import CrudPage from '@/components/CrudPage.vue'
import type { Field } from '@/components/fields'
import { groupPath } from '@/features/productGroups'
import { productGroupSchema } from '@/features/schemas'
import { useAllProductGroupsStore, useProductGroupStore } from '@/stores/useCrudStore'
import type { ProductGroup } from '@/types/models'

const store = useProductGroupStore()
// A página mostra uma parte; o caminho e as opções precisam de todos.
const all = useAllProductGroupsStore()
watch(
  () => store.items,
  () => all.fetch({}),
)
const fields = computed<Field[]>(() => [
  { key: 'name', label: 'Nome', required: true, wide: true },
  {
    key: 'parentId',
    label: 'Dentro do grupo',
    type: 'select',
    options: [
      { value: '', label: 'Nenhum (grupo principal)' },
      ...all.items.filter((g) => !g.parentId).map((g) => ({ value: g.id, label: `${g.name} (${g.code})` })),
    ],
  },
  {
    key: 'prefix',
    label: 'Sigla',
    required: true,
    help: 'groups.prefix',
    hint: 'De 2 a 5 letras ou números, como FIL.',
  },
])
const columns = [
  { label: 'Código', value: (g: ProductGroup) => g.code },
  { label: 'Grupo', value: (g: ProductGroup) => (g.parentId ? groupPath(all.items, g.id) : g.name), title: true },
  { label: 'Código das peças', value: (g: ProductGroup) => `${g.code}-0001, ${g.code}-0002...` },
]
const toForm = (g?: ProductGroup) => ({ name: g?.name ?? '', parentId: g?.parentId ?? '', prefix: g?.prefix ?? '' })
</script>

<template>
  <CrudPage
    title="Grupos de produtos"
    singular="grupo"
    :store="store"
    :help="{ page: 'groups.page', list: 'groups.list' }"
    :columns="columns"
    :fields="fields"
    :schema="productGroupSchema"
    :toForm="toForm"
  />
</template>
