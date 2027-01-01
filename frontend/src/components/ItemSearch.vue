<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, useId } from 'vue'
import { useItemSearch } from '@/composables/useItemSearch'
import { ITEM_LABEL } from '@/features/labels'
import { directMatch } from '@/features/orderItems'
import type { CatalogItem } from '@/types/models'
import { formatMoney, formatQuantity } from '@/utils/format'
import HelpPopover from './HelpPopover.vue'

const emit = defineEmits<{ select: [item: CatalogItem] }>()
const { results, loading, error, search, clear } = useItemSearch()
const id = useId()
const text = ref('')
const open = ref(false)
/** Posição escolhida com as setas; -1 é nenhuma. */
const active = ref(-1)
let timer: ReturnType<typeof setTimeout> | undefined

function load() {
  clearTimeout(timer)
  active.value = -1
  open.value = true
  return search(text.value)
}
function onInput() {
  // Resultados do texto anterior não podem ser escolhidos por engano.
  clear()
  active.value = -1
  open.value = true
  loading.value = true
  clearTimeout(timer)
  timer = setTimeout(load, 250)
}
function close() {
  clearTimeout(timer)
  clear()
  open.value = false
  active.value = -1
}
function choose(item: CatalogItem) {
  emit('select', item)
  text.value = ''
  close()
}
async function move(step: number) {
  if (!open.value) await load()
  const count = results.value.length
  if (!count) return
  active.value = active.value < 0 && step < 0 ? count - 1 : (active.value + step + count) % count
  await nextTick()
  document.getElementById(`${id}-${active.value}`)?.scrollIntoView?.({ block: 'nearest' })
}
/** Leitores de código de barras digitam e enviam Enter antes de a busca terminar. */
async function onEnter() {
  const chosen = results.value[active.value]
  if (chosen) return choose(chosen)
  if (!text.value.trim()) return
  const typed = text.value
  const found = await load()
  const match = found && text.value === typed && directMatch(found, typed)
  if (match) choose(match)
}
onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <div class="relative">
    <div class="mb-1 flex items-center justify-between gap-2">
      <label class="block text-sm font-medium" :for="id">Adicionar peça ou serviço</label>
      <HelpPopover topic="os.form.items" />
    </div>
    <input
      :id="id"
      v-model="text"
      name="itemSearch"
      class="input"
      type="text"
      role="combobox"
      autocomplete="off"
      aria-autocomplete="list"
      placeholder="Nome, código interno ou do fabricante"
      :aria-expanded="open"
      :aria-controls="`${id}-list`"
      :aria-activedescendant="active >= 0 ? `${id}-${active}` : undefined"
      @input="onInput"
      @click="open || load()"
      @blur="close"
      @keydown.down.prevent="move(1)"
      @keydown.up.prevent="move(-1)"
      @keydown.enter.prevent="onEnter"
      @keydown.esc="close"
    />
    <div v-show="open" class="card absolute z-20 mt-1 max-h-80 w-full overflow-y-auto !p-0 shadow-lg">
      <ul :id="`${id}-list`" role="listbox" aria-label="Peças e serviços">
        <li
          v-for="(item, index) in results"
          :id="`${id}-${index}`"
          :key="item.type + item.refId"
          role="option"
          class="flex cursor-pointer items-center justify-between gap-3 px-3 py-2.5 text-sm"
          :aria-selected="index === active"
          :style="index === active ? { background: 'var(--color-surface-2)' } : {}"
          @mousemove="active = index"
          @mousedown.prevent
          @click="choose(item)"
        >
          <span class="min-w-0">
            <span class="block">{{ item.description }}</span>
            <span class="muted block text-xs">
              {{ [ITEM_LABEL[item.type], item.sku, item.code].filter(Boolean).join(' · ') }}
            </span>
          </span>
          <span class="shrink-0 text-right">
            <span class="block">{{ formatMoney(item.unitPriceCents) }}</span>
            <span
              v-if="item.stockQty !== undefined"
              class="block text-xs"
              :style="{ color: item.stockQty > 0 ? 'var(--color-muted)' : 'var(--text-warning)' }"
            >
              Estoque: {{ formatQuantity(item.stockQty) }}
            </span>
          </span>
        </li>
      </ul>
      <p v-if="error" class="link-danger p-3" role="alert">{{ error }}</p>
      <p v-else-if="!results.length" class="muted p-3 text-sm" role="status">
        {{ loading ? 'Buscando...' : 'Nenhuma peça ou serviço encontrado.' }}
      </p>
    </div>
  </div>
</template>
