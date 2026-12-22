<script setup lang="ts">
import { ref, watch } from 'vue'
import { useUiStore } from '@/stores/useUiStore'
import ModalDialog from './ModalDialog.vue'

const ui = useUiStore()
const typed = ref('')
watch(
  () => ui.pending,
  () => (typed.value = ''),
)
</script>

<template>
  <ModalDialog v-if="ui.pending" :title="ui.pending.title" @close="ui.answer(false)">
    <p class="mb-3 text-sm">{{ ui.pending.message }}</p>
    <label v-if="ui.pending.phrase" class="mb-3 block text-sm">
      Digite <strong>{{ ui.pending.phrase }}</strong> para confirmar
      <input v-model="typed" class="input mt-1" />
    </label>
    <div class="flex justify-end gap-2">
      <button type="button" class="btn" @click="ui.answer(false)">Voltar</button>
      <button
        type="button"
        class="btn btn-primary"
        :disabled="!!ui.pending.phrase && typed !== ui.pending.phrase"
        @click="ui.answer(true)"
      >
        Confirmar
      </button>
    </div>
  </ModalDialog>
  <div class="no-print fixed bottom-4 right-4 z-50 space-y-2" aria-live="polite">
    <div
      v-for="t in ui.toasts"
      :key="t.id"
      class="card max-w-sm text-sm shadow-lg"
      :style="{ borderColor: t.error ? 'var(--color-danger)' : 'var(--color-success)' }"
      :role="t.error ? 'alert' : 'status'"
    >
      {{ t.message }}
    </div>
  </div>
</template>
