<script setup lang="ts">
import { ref, watch } from 'vue'
import { useUiStore } from '@/stores/useUiStore'
import AppIcon from './AppIcon.vue'
import ModalDialog from './ModalDialog.vue'

const ui = useUiStore()
const typed = ref('')
watch(
  () => ui.pending,
  () => (typed.value = ''),
)
</script>

<template>
  <ModalDialog v-if="ui.pending" :title="ui.pending.title" :help="ui.pending.help" @close="ui.answer(false)">
    <p class="mb-3 text-sm">{{ ui.pending.message }}</p>
    <label v-if="ui.pending.phrase" class="mb-3 block text-sm">
      Digite <strong>{{ ui.pending.phrase }}</strong> para confirmar
      <input v-model="typed" class="input mt-1" />
    </label>
    <div class="flex justify-end gap-2 max-sm:[&>*]:flex-1">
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
  <div
    class="no-print pointer-events-none fixed inset-x-4 bottom-[calc(var(--tabbar)+1rem)] z-50 flex flex-col items-end gap-2"
    aria-live="polite"
  >
    <div
      v-for="t in ui.toasts"
      :key="t.id"
      class="card pointer-events-auto flex w-full max-w-sm items-center gap-3 text-sm shadow-lg"
      :style="{ borderColor: t.error ? 'var(--color-danger)' : 'var(--color-success)' }"
      :role="t.error ? 'alert' : 'status'"
    >
      <AppIcon
        :name="t.error ? 'alert' : 'check'"
        :style="{ color: t.error ? 'var(--color-danger)' : 'var(--color-success)' }"
      />
      <span class="min-w-0">{{ t.message }}</span>
    </div>
  </div>
</template>
