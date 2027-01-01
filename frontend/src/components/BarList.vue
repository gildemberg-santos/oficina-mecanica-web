<script lang="ts">
export interface BarItem {
  label: string
  value: number
  /** O valor como aparece na tela. */
  text: string
  to?: string
  danger?: boolean
}
</script>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'

/** Barras horizontais: o nome e o valor vão escritos; a barra é só o apoio visual. */
const props = defineProps<{ items: BarItem[] }>()
const max = computed(() => Math.max(0, ...props.items.map((i) => i.value)))
// Um valor pequeno ainda precisa aparecer ao lado de um grande.
const width = (value: number) => (value > 0 ? `${Math.max(1, (value / max.value) * 100)}%` : '0')
</script>

<template>
  <ul class="space-y-1">
    <li v-for="item in items" :key="item.label">
      <component
        :is="item.to ? RouterLink : 'div'"
        v-bind="item.to ? { to: item.to } : {}"
        class="block rounded-md py-1.5 text-sm"
        :class="item.to ? 'min-h-11 hover:underline' : ''"
      >
        <span class="flex items-baseline justify-between gap-3">
          <span :style="item.danger ? { color: 'var(--color-danger)' } : {}">{{ item.label }}</span>
          <strong class="tabular-nums">{{ item.text }}</strong>
        </span>
        <span aria-hidden="true" class="mt-1 block h-2.5">
          <span
            class="bar block h-full rounded-r"
            :style="{ width: width(item.value), background: item.danger ? 'var(--color-danger)' : 'var(--link)' }"
          />
        </span>
      </component>
    </li>
  </ul>
</template>
