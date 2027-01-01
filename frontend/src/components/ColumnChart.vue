<script setup lang="ts">
import { computed, ref } from 'vue'
import { formatMoney } from '@/utils/format'

/** Colunas lado a lado, uma por série, num só eixo começando em zero. */
const props = defineProps<{
  series: { label: string; color: string }[]
  items: { name: string; values: number[]; text: string }[]
}>()

const selected = ref<number | null>(null)
const max = computed(() => Math.max(1, ...props.items.flatMap((i) => i.values)))
const lines = [1, 0.75, 0.5, 0.25, 0]
// Um mês com mais devoluções que vendas fica sem coluna; o valor continua no texto.
const height = (value: number) => (value > 0 ? `${Math.max(1, (value / max.value) * 100)}%` : '0')
</script>

<template>
  <div>
    <ul class="muted mb-2 flex gap-4 text-xs">
      <li v-for="s in series" :key="s.label" class="flex items-center gap-1.5">
        <span aria-hidden="true" class="size-2.5 rounded-sm" :style="{ background: s.color }" />{{ s.label }}
      </li>
    </ul>
    <p class="muted mb-2 min-h-10 text-sm" aria-live="polite">
      {{ selected === null ? `Maior valor do eixo: ${formatMoney(max)}` : items[selected]?.text }}
    </p>
    <div class="relative h-40">
      <div aria-hidden="true" class="absolute inset-0 flex flex-col justify-between">
        <span v-for="line in lines" :key="line" class="block h-px" style="background: var(--color-border)" />
      </div>
      <div class="absolute inset-0 flex">
        <button
          v-for="(item, i) in items"
          :key="item.name"
          type="button"
          class="flex min-w-0 flex-1 items-end justify-center gap-0.5 rounded-md px-0.5"
          :style="selected === i ? { background: 'var(--color-surface-2)', opacity: 0.9 } : {}"
          :aria-label="item.text"
          @mouseenter="selected = i"
          @focus="selected = i"
          @click="selected = i"
        >
          <span
            v-for="(value, s) in item.values"
            :key="s"
            aria-hidden="true"
            class="block w-full max-w-6 rounded-t"
            :style="{ height: height(value), background: series[s]?.color }"
          />
        </button>
      </div>
    </div>
    <div aria-hidden="true" class="muted flex pt-1 text-xs">
      <span v-for="item in items" :key="item.name" class="flex-1 text-center">{{ item.name }}</span>
    </div>
  </div>
</template>
