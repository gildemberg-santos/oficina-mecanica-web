<script setup lang="ts">
import { onMounted, onUnmounted, ref, useId } from 'vue'

defineProps<{ title: string }>()
const emit = defineEmits<{ close: [] }>()
const panel = ref<HTMLElement>()
const titleId = useId()
const previous = document.activeElement as HTMLElement | null

onMounted(() => panel.value?.querySelector<HTMLElement>('input, select, textarea, button')?.focus())
onUnmounted(() => previous?.focus())
</script>

<template>
  <div class="fixed inset-0 z-40 !m-0 flex items-start justify-center overflow-y-auto bg-black/50 p-4">
    <div
      ref="panel"
      class="card my-8 w-full max-w-lg"
      role="dialog"
      aria-modal="true"
      :aria-labelledby="titleId"
      @keydown.esc="emit('close')"
    >
      <div class="mb-3 flex items-center justify-between">
        <h3 :id="titleId" class="text-lg font-semibold">{{ title }}</h3>
        <button type="button" class="px-2 text-xl" aria-label="Fechar" @click="emit('close')">×</button>
      </div>
      <slot />
    </div>
  </div>
</template>
