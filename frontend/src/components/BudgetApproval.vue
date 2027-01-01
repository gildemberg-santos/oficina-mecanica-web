<script setup lang="ts">
import HelpPopover from './HelpPopover.vue'
import { computed, ref } from 'vue'
import type { WorkOrder } from '@/types/models'
import { formatMoney } from '@/utils/format'

const props = defineProps<{ order: WorkOrder; busy: boolean }>()
const emit = defineEmits<{ approve: [items: number[], note: string]; refuse: [note: string] }>()

const picked = ref(props.order.items.map((_, index) => index))
const note = ref('')
const total = computed(() => picked.value.reduce((sum, index) => sum + props.order.items[index].totalCents, 0))
</script>

<template>
  <section class="card space-y-3 text-sm" aria-labelledby="budget-title">
    <div class="flex items-center justify-between gap-2">
      <h3 id="budget-title" class="font-semibold">Resposta do cliente</h3>
      <HelpPopover topic="os.budget" />
    </div>
    <p v-if="order.expired" class="link-danger" role="alert">
      Orçamento vencido. Edite e atualize a validade para poder aprovar.
    </p>
    <template v-else>
      <p class="muted">Desmarque os itens que o cliente não aprovou.</p>
      <label v-for="(item, index) in order.items" :key="index" class="flex min-h-11 items-center gap-3 md:min-h-8">
        <input v-model="picked" type="checkbox" :value="index" />
        <span class="min-w-0 flex-1">{{ item.description }}</span>
        <span class="num">{{ formatMoney(item.totalCents) }}</span>
      </label>
      <p class="text-right font-semibold" data-testid="approved-total">Total aprovado: {{ formatMoney(total) }}</p>
    </template>
    <label class="block"
      >Como o cliente respondeu (opcional)
      <input v-model="note" class="input" maxlength="200" placeholder="Ex.: por WhatsApp" />
    </label>
    <div class="flex flex-wrap gap-2 max-sm:[&>*]:flex-1">
      <button
        v-if="!order.expired"
        type="button"
        class="btn btn-primary"
        :disabled="busy || !picked.length"
        @click="emit('approve', picked, note)"
      >
        Aprovar orçamento
      </button>
      <button type="button" class="btn btn-danger" :disabled="busy" @click="emit('refuse', note)">
        Recusar orçamento
      </button>
    </div>
  </section>
</template>
