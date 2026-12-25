<script setup lang="ts">
import { onMounted, onUnmounted, ref, useId } from 'vue'
import AppIcon from './AppIcon.vue'

defineProps<{ title: string; wide?: boolean }>()
const emit = defineEmits<{ close: [] }>()
const panel = ref<HTMLElement>()
const titleId = useId()
const previous = document.activeElement as HTMLElement | null

// Começa pelo conteúdo; o botão de fechar só recebe o foco quando não há outro.
onMounted(() => {
  const selector = 'input, select, textarea, button'
  const first = panel.value?.querySelector<HTMLElement>(`.modal-body :is(${selector})`)
  ;(first ?? panel.value?.querySelector<HTMLElement>(selector))?.focus()
})
onUnmounted(() => previous?.focus())
</script>

<template>
  <!-- No celular o diálogo sobe da borda inferior, ao alcance do polegar. -->
  <div class="fixed inset-0 z-40 !m-0 flex items-end justify-center bg-black/50 sm:items-center sm:p-4">
    <div
      ref="panel"
      class="card flex max-h-[92dvh] w-full flex-col !p-0 shadow-2xl max-sm:!rounded-b-none"
      :class="wide ? 'sm:max-w-4xl' : 'sm:max-w-lg'"
      role="dialog"
      aria-modal="true"
      :aria-labelledby="titleId"
      @keydown.esc="emit('close')"
    >
      <div
        class="flex items-center justify-between gap-3 border-b py-2 pl-4 pr-2"
        style="border-color: var(--color-border)"
      >
        <h3 :id="titleId" class="min-w-0 text-lg font-semibold">{{ title }}</h3>
        <button
          type="button"
          class="muted flex h-11 w-11 shrink-0 items-center justify-center"
          aria-label="Fechar"
          @click="emit('close')"
        >
          <AppIcon name="close" />
        </button>
      </div>
      <div class="modal-body min-h-0 overflow-y-auto p-4 pb-[max(1rem,env(safe-area-inset-bottom))]">
        <slot />
      </div>
    </div>
  </div>
</template>
