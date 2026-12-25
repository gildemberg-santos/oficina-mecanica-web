<script setup lang="ts">
import { PAYMENT_LABEL } from '@/features/labels'
import type { CashMovement } from '@/types/models'
import { formatDate, formatMoney } from '@/utils/format'

defineProps<{ movements: CashMovement[]; editable: boolean }>()
const emit = defineEmits<{ edit: [movement: CashMovement]; remove: [id: string] }>()
</script>

<template>
  <p v-if="!movements.length" class="card muted !py-8 text-center text-sm">Nenhum movimento.</p>
  <div v-else class="card overflow-x-auto !p-0">
    <table class="table">
      <thead>
        <tr>
          <th>Data</th>
          <th>Descrição</th>
          <th>Categoria</th>
          <th>Pagamento</th>
          <th class="num">Valor</th>
          <th v-if="editable">Ações</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="m in movements" :key="m.id">
          <td data-label="Data">{{ formatDate(m.createdAt) }}</td>
          <td class="cell-title">{{ m.description }}</td>
          <td data-label="Categoria">{{ m.category }}</td>
          <td data-label="Pagamento">{{ PAYMENT_LABEL[m.paymentMethod] }}</td>
          <td
            class="num font-semibold"
            data-label="Valor"
            :style="{ color: m.type === 'entrada' ? 'var(--text-success)' : 'var(--color-danger)' }"
          >
            {{ m.type === 'entrada' ? '+' : '-' }}{{ formatMoney(m.amountCents) }}
          </td>
          <td v-if="editable" class="cell-actions">
            <button v-if="!m.workOrderId && !m.feeOf" type="button" class="link" @click="emit('edit', m)">
              Editar
            </button>
            <button v-if="!m.feeOf" type="button" class="link-danger" @click="emit('remove', m.id)">Excluir</button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
