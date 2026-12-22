<script setup lang="ts">
import { STATUS_LABEL } from '@/features/labels'
import type { WorkOrderStatus } from '@/types/models'

defineProps<{ status: WorkOrderStatus }>()
const color: Record<WorkOrderStatus, string> = {
  aberto: 'bg-blue-600',
  em_andamento: 'bg-amber-600',
  aguardando_peca: 'bg-orange-600',
  pronto: 'bg-green-700',
  entregue: 'bg-violet-700',
  cancelado: 'bg-red-700',
}
</script>

<template>
  <span class="rounded px-2 py-0.5 text-xs font-semibold text-white" :class="color[status]">{{
    STATUS_LABEL[status]
  }}</span>
</template>
