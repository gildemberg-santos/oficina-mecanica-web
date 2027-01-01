<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId } from 'vue'
import { useHelpContext } from '@/composables/useHelpContext'
import { TOPICS, type TopicKey } from '@/help/topics'
import { visibleLines } from '@/help/types'
import AppIcon from './AppIcon.vue'

/** Botão "?" que abre, com clique ou toque, a explicação do que está ao lado. */
const props = defineProps<{
  topic: TopicKey
  /** Texto visível ao lado do "?", quando não há um título por perto. */
  label?: string
}>()

const context = useHelpContext()
const open = ref(false)
const button = ref<HTMLButtonElement>()
const panel = ref<HTMLElement>()
const closeButton = ref<HTMLButtonElement>()
const target = ref<HTMLElement>(document.body)
const position = ref<Record<string, string>>({})
const id = useId()
const titleId = `${id}-title`
const help = computed(() => TOPICS[props.topic])
const lines = computed(() => (open.value ? visibleLines(help.value.lines, context()) : []))

const MARGIN = 8
/** Perto do botão e sempre inteiro dentro da tela, abaixo ou acima dele. */
function place() {
  const anchor = button.value?.getBoundingClientRect()
  if (!anchor) return
  const screen = document.documentElement.clientWidth
  const height = window.innerHeight
  const width = Math.min(320, screen - 2 * MARGIN)
  const left = Math.max(MARGIN, Math.min(anchor.left + anchor.width / 2 - width / 2, screen - width - MARGIN))
  const below = height - anchor.bottom - 2 * MARGIN
  const above = anchor.top - 2 * MARGIN
  const down = below >= (panel.value?.scrollHeight ?? 0) || below >= above
  position.value = {
    width: `${width}px`,
    left: `${left}px`,
    maxHeight: `${Math.max(120, down ? below : above)}px`,
    ...(down ? { top: `${anchor.bottom + 4}px` } : { bottom: `${height - anchor.top + 4}px` }),
  }
}
function listen(on: boolean) {
  const change = on ? window.addEventListener : window.removeEventListener
  change('resize', place)
  change('scroll', place, true)
}
async function show() {
  // Dentro de um diálogo, o popover fica nele: fora, o leitor de tela não o alcançaria.
  target.value = button.value?.closest<HTMLElement>('[role="dialog"]') ?? document.body
  position.value = {}
  open.value = true
  await nextTick()
  place()
  panel.value?.focus()
  listen(true)
}
function close() {
  if (!open.value) return
  open.value = false
  listen(false)
  button.value?.focus()
}
function onTab(event: KeyboardEvent) {
  // Nas pontas, fecha e deixa o Tab seguir a partir do botão.
  if (event.shiftKey ? event.target === panel.value : event.target === closeButton.value) close()
}
onBeforeUnmount(() => listen(false))
</script>

<template>
  <span class="help-anchor no-print">
    <!-- Nome curto e fixo; o assunto vai na descrição, para não se confundir com os botões de ação. -->
    <button
      ref="button"
      type="button"
      class="help-button"
      aria-label="Ajuda"
      :title="help.title"
      aria-haspopup="dialog"
      :aria-expanded="open"
      :data-help="topic"
      @click.stop.prevent="open ? close() : show()"
      @keydown.esc="open && ($event.stopPropagation(), close())"
    >
      <span class="help-mark" aria-hidden="true">?</span>
      <span v-if="label" aria-hidden="true">{{ label }}</span>
    </button>
    <Teleport v-if="open" :to="target">
      <!-- Recebe o toque fora, para ele só fechar a ajuda e não acionar o que está embaixo. -->
      <div class="no-print fixed inset-0 z-50" data-testid="help-backdrop" @click.stop="close" />
      <div
        ref="panel"
        class="help-popover card no-print"
        role="dialog"
        :aria-labelledby="titleId"
        tabindex="-1"
        :style="position"
        @keydown.esc.stop.prevent="close"
        @keydown.tab="onTab"
      >
        <div class="flex items-start justify-between gap-2">
          <h4 :id="titleId" class="min-w-0 pt-2.5 text-sm font-semibold">{{ help.title }}</h4>
          <button
            ref="closeButton"
            type="button"
            class="muted -mr-2 flex h-11 w-11 shrink-0 items-center justify-center"
            aria-label="Fechar ajuda"
            @click="close"
          >
            <AppIcon name="close" />
          </button>
        </div>
        <ul class="space-y-2 text-sm font-normal">
          <li v-for="line in lines" :key="line">{{ line }}</li>
        </ul>
      </div>
    </Teleport>
  </span>
</template>
