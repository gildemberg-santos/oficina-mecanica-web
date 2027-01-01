<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useHelpContext } from '@/composables/useHelpContext'
import { SCREEN_BY_ROUTE, SCREENS } from '@/help/screens'
import { visibleLines } from '@/help/types'
import ModalDialog from './ModalDialog.vue'

/** "Como usar esta tela": o passo a passo da rota atual. */
const route = useRoute()
const context = useHelpContext(() => !!route.meta?.public || route.path === '/login')
const open = ref(false)
const screen = computed(() => {
  const key = SCREEN_BY_ROUTE[route.matched?.at(-1)?.path ?? '']
  return key ? SCREENS[key] : null
})
const steps = computed(() => (open.value && screen.value ? visibleLines(screen.value.lines, context()) : []))
watch(
  () => route.fullPath,
  () => (open.value = false),
)
</script>

<template>
  <div v-if="screen" class="no-print">
    <button type="button" class="btn screen-help w-full" aria-haspopup="dialog" @click="open = true">
      <span class="help-mark" aria-hidden="true">?</span>Como usar esta tela
    </button>
    <!-- No body: o cabeçalho e o menu têm camadas próprias, que prenderiam o diálogo. -->
    <Teleport to="body">
      <ModalDialog v-if="open" :title="screen.title" dismissible @close="open = false">
        <ol class="list-decimal space-y-2 pl-5 text-sm">
          <li v-for="step in steps" :key="step">{{ step }}</li>
        </ol>
        <button type="button" class="btn btn-primary mt-4 w-full" @click="open = false">Entendi</button>
      </ModalDialog>
    </Teleport>
  </div>
</template>
