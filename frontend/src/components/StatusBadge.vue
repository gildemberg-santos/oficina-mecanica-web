<script setup lang="ts">
import { STATUS_LABEL } from '@/features/labels'
import type { WorkOrderStatus } from '@/types/models'

defineProps<{ status: WorkOrderStatus }>()
const tone: Record<WorkOrderStatus, string> = {
  aberto: 'var(--color-brand-500)',
  em_andamento: 'var(--color-warning)',
  aguardando_peca: '#ea580c',
  pronto: 'var(--color-success)',
  entregue: '#7c3aed',
  cancelado: 'var(--color-danger)',
}
</script>

<template>
  <span class="badge" :style="{ '--tone': tone[status] }">{{ STATUS_LABEL[status] }}</span>
</template>
