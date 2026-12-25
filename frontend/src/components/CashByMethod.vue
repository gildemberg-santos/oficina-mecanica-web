<script setup lang="ts">
import { PAYMENT_LABEL } from '@/features/labels'
import type { CashDetail } from '@/types/models'
import { formatMoney } from '@/utils/format'

defineProps<{ summary: CashDetail['summary'] }>()
</script>

<template>
  <dl class="flex flex-wrap gap-x-6 gap-y-1.5 text-sm">
    <div data-testid="drawer">
      <dt class="muted inline">Dinheiro na gaveta:</dt>
      <dd class="ml-1 inline font-semibold">{{ formatMoney(summary.drawerCents) }}</dd>
    </div>
    <div v-for="m in summary.byMethod.filter((x) => x.paymentMethod !== 'dinheiro')" :key="m.paymentMethod">
      <dt class="muted inline">{{ PAYMENT_LABEL[m.paymentMethod] }}:</dt>
      <dd class="ml-1 inline font-semibold">{{ formatMoney(m.balanceCents) }}</dd>
    </div>
  </dl>
</template>
