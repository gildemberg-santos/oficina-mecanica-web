<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { z } from 'zod'
import CrudPage from '@/components/CrudPage.vue'
import FormModal from '@/components/FormModal.vue'
import type { Field } from '@/components/fields'
import { groupOptions, groupPath } from '@/features/productGroups'
import { productSchema } from '@/features/schemas'
import { productsApi } from '@/services/endpoints'
import { useAllProductGroupsStore, useProductStore } from '@/stores/useCrudStore'
import type { Product } from '@/types/models'
import { centsToInput, formatMoney, formatQuantity, parseQuantity } from '@/utils/format'

const store = useProductStore()
const groups = useAllProductGroupsStore()
onMounted(() => groups.fetch({}))
const options = computed(() => groupOptions(groups.items))
const fields = computed<Field[]>(() => [
  { key: 'description', label: 'Descrição', required: true, wide: true },
  {
    key: 'groupId',
    label: 'Grupo',
    help: 'products.group',
    type: 'select',
    required: true,
    wide: true,
    options: [
      { value: '', label: options.value.length ? 'Escolha...' : 'Cadastre antes em Grupos de produtos' },
      ...options.value,
    ],
    hint: 'Define o código interno, como FIL-OLE-0001. Trocar o grupo gera outro código.',
  },
  { key: 'code', label: 'Código do fabricante', hint: 'Ou o código de barras.' },
  { key: 'salePriceCents', label: 'Preço de venda (R$)', help: 'products.cost', inputmode: 'decimal', required: true },
  { key: 'costCents', label: 'Preço de custo (R$)', inputmode: 'decimal' },
  { key: 'stockQty', label: 'Estoque inicial', help: 'products.stock', inputmode: 'decimal', createOnly: true },
  { key: 'minStockQty', label: 'Estoque mínimo', help: 'products.stock', inputmode: 'decimal' },
])
const low = (p: Product) => p.minStockQty > 0 && p.stockQty <= p.minStockQty
const columns = [
  { label: 'Código interno', value: (p: Product) => p.sku || '-' },
  { label: 'Cód. fabricante', value: (p: Product) => p.code || '-' },
  { label: 'Descrição', value: (p: Product) => p.description, title: true },
  { label: 'Grupo', value: (p: Product) => groupPath(groups.items, p.groupId) },
  { label: 'Estoque', value: (p: Product) => formatQuantity(p.stockQty), highlight: low, numeric: true },
  { label: 'Mínimo', value: (p: Product) => formatQuantity(p.minStockQty), numeric: true },
  { label: 'Venda', value: (p: Product) => formatMoney(p.salePriceCents), numeric: true },
]
const toForm = (p?: Product) => ({
  description: p?.description ?? '',
  groupId: p?.groupId ?? '',
  code: p?.code ?? '',
  salePriceCents: p ? centsToInput(p.salePriceCents) : '',
  costCents: p ? centsToInput(p.costCents) : '',
  ...(p ? {} : { stockQty: '0' }),
  minStockQty: p ? String(p.minStockQty).replace('.', ',') : '0',
})

const moving = ref<Product | null>(null)
const moveFields: Field[] = [
  {
    key: 'type',
    label: 'Tipo',
    type: 'select',
    options: [
      { value: 'entrada', label: 'Entrada' },
      { value: 'saida', label: 'Saída' },
    ],
  },
  { key: 'quantity', label: 'Quantidade', inputmode: 'decimal', required: true },
  { key: 'reason', label: 'Motivo', wide: true },
]
const moveSchema = z.object({
  type: z.enum(['entrada', 'saida']),
  reason: z.string(),
  quantity: z
    .string()
    .transform((v) => parseQuantity(v) ?? 0)
    .refine((v) => v > 0, 'Quantidade inválida'),
})
async function move(value: unknown) {
  await productsApi.moveStock(moving.value!.id, value as z.infer<typeof moveSchema>)
  await store.fetch()
}
</script>

<template>
  <CrudPage
    title="Produtos / Estoque"
    singular="peça"
    :store="store"
    :help="{ page: 'products.page', list: 'products.list' }"
    :columns="columns"
    :fields="fields"
    :schema="productSchema"
    :toForm="toForm"
    :toggle="{ param: 'lowStock', label: 'Estoque baixo' }"
    :choice="{ param: 'groupId', label: 'Grupo', options }"
  >
    <template #actions="{ item }">
      <button type="button" class="link" @click="moving = item">Movimentar</button>
    </template>
  </CrudPage>
  <FormModal
    v-if="moving"
    :title="`Movimentar estoque: ${moving.description}`"
    :fields="moveFields"
    :schema="moveSchema"
    help="products.move"
    :initial="{ type: 'entrada', quantity: '', reason: '' }"
    :submit="move"
    @close="moving = null"
  />
</template>
