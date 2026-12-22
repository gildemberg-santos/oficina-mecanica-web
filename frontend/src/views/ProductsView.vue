<script setup lang="ts">
import { ref } from 'vue'
import { z } from 'zod'
import CrudPage from '@/components/CrudPage.vue'
import FormModal from '@/components/FormModal.vue'
import type { Field } from '@/components/fields'
import { productSchema } from '@/features/schemas'
import { productsApi } from '@/services/endpoints'
import { useProductStore } from '@/stores/useCrudStore'
import type { Product } from '@/types/models'
import { centsToInput, formatMoney, formatQuantity, parseQuantity } from '@/utils/format'

const store = useProductStore()
const fields: Field[] = [
  { key: 'description', label: 'Descrição', required: true, wide: true },
  { key: 'code', label: 'Código' },
  { key: 'salePriceCents', label: 'Preço de venda (R$)', inputmode: 'decimal', required: true },
  { key: 'costCents', label: 'Preço de custo (R$)', inputmode: 'decimal' },
  { key: 'stockQty', label: 'Estoque atual', inputmode: 'decimal' },
  { key: 'minStockQty', label: 'Estoque mínimo', inputmode: 'decimal' },
]
const low = (p: Product) => p.minStockQty > 0 && p.stockQty <= p.minStockQty
const columns = [
  { label: 'Código', value: (p: Product) => p.code || '-' },
  { label: 'Descrição', value: (p: Product) => p.description },
  { label: 'Estoque', value: (p: Product) => formatQuantity(p.stockQty), highlight: low },
  { label: 'Mínimo', value: (p: Product) => formatQuantity(p.minStockQty) },
  { label: 'Venda', value: (p: Product) => formatMoney(p.salePriceCents) },
]
const toForm = (p?: Product) => ({
  description: p?.description ?? '',
  code: p?.code ?? '',
  salePriceCents: p ? centsToInput(p.salePriceCents) : '',
  costCents: p ? centsToInput(p.costCents) : '',
  stockQty: p ? String(p.stockQty).replace('.', ',') : '0',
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
