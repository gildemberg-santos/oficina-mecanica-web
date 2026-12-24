<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { z } from 'zod'
import CrudPage from '@/components/CrudPage.vue'
import FormModal from '@/components/FormModal.vue'
import type { Field } from '@/components/fields'
import { productSchema } from '@/features/schemas'
import { productsApi } from '@/services/endpoints'
import { useProductGroupStore, useProductStore } from '@/stores/useCrudStore'
import type { Product } from '@/types/models'
import { centsToInput, formatMoney, formatQuantity, parseQuantity } from '@/utils/format'

const store = useProductStore()
const groups = useProductGroupStore()
onMounted(() => groups.fetch({}))
const groupOptions = computed(() => groups.items.map((g) => ({ value: g.id, label: `${g.name} (${g.prefix})` })))
const groupName = (id: string) => groups.items.find((g) => g.id === id)?.name ?? '-'
const fields = computed<Field[]>(() => [
  { key: 'description', label: 'Descrição', required: true, wide: true },
  {
    key: 'groupId',
    label: 'Grupo',
    type: 'select',
    options: [{ value: '', label: 'Sem grupo' }, ...groupOptions.value],
  },
  { key: 'sku', label: 'SKU', hint: 'Deixe vazio para gerar pelo grupo, como FIL-0001.' },
  { key: 'code', label: 'Código', hint: 'Do fabricante ou de barras.' },
  { key: 'salePriceCents', label: 'Preço de venda (R$)', inputmode: 'decimal', required: true },
  { key: 'costCents', label: 'Preço de custo (R$)', inputmode: 'decimal' },
  { key: 'stockQty', label: 'Estoque inicial', inputmode: 'decimal', createOnly: true },
  { key: 'minStockQty', label: 'Estoque mínimo', inputmode: 'decimal' },
])
const low = (p: Product) => p.minStockQty > 0 && p.stockQty <= p.minStockQty
const columns = [
  { label: 'SKU', value: (p: Product) => p.sku || '-' },
  { label: 'Código', value: (p: Product) => p.code || '-' },
  { label: 'Descrição', value: (p: Product) => p.description },
  { label: 'Grupo', value: (p: Product) => groupName(p.groupId) },
  { label: 'Estoque', value: (p: Product) => formatQuantity(p.stockQty), highlight: low },
  { label: 'Mínimo', value: (p: Product) => formatQuantity(p.minStockQty) },
  { label: 'Venda', value: (p: Product) => formatMoney(p.salePriceCents) },
]
const toForm = (p?: Product) => ({
  description: p?.description ?? '',
  groupId: p?.groupId ?? '',
  sku: p?.sku ?? '',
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
    :columns="columns"
    :fields="fields"
    :schema="productSchema"
    :toForm="toForm"
    :toggle="{ param: 'lowStock', label: 'Estoque baixo' }"
    :choice="{ param: 'groupId', label: 'Grupo', options: groupOptions }"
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
    :initial="{ type: 'entrada', quantity: '', reason: '' }"
    :submit="move"
    @close="moving = null"
  />
</template>
