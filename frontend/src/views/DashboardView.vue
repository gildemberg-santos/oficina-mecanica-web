<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import ModalDialog from '@/components/ModalDialog.vue'
import { useDashboardLayout } from '@/composables/useDashboardLayout'
import { cardValue, moveCard, orderedCards, SECTION_LABEL, type Section } from '@/features/dashboardCards'
import { useDashboardStore } from '@/stores/useDashboardStore'

const store = useDashboardStore()
const layout = useDashboardLayout()
const configuring = ref(false)
const sections = Object.keys(SECTION_LABEL) as Section[]
const cards = computed(() => orderedCards(layout.value))
const visible = (section: Section) =>
  cards.value.filter((c) => c.section === section && !layout.value.hidden.includes(c.key))

function toggle(key: string) {
  const hidden = layout.value.hidden
  layout.value.hidden = hidden.includes(key) ? hidden.filter((k) => k !== key) : [...hidden, key]
}
onMounted(store.load)
</script>

<template>
  <div>
    <div class="mb-4 flex items-center justify-between gap-3">
      <h2 class="text-2xl font-bold">Dashboard</h2>
      <button type="button" class="btn" @click="configuring = true">Personalizar</button>
    </div>
    <p v-if="store.error" class="link-danger" role="alert">{{ store.error }}</p>
    <p v-else-if="!store.summary" class="muted">Carregando...</p>
    <template v-else>
      <section v-for="section in sections" :key="section" class="mb-5">
        <h3 v-if="visible(section).length" class="mb-2 font-semibold">{{ SECTION_LABEL[section] }}</h3>
        <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
          <RouterLink v-for="c in visible(section)" :key="c.key" :to="c.to(store.summary.today)" class="card block">
            <div class="muted text-sm">{{ c.label }}</div>
            <div
              class="mt-1 text-2xl font-semibold"
              :style="c.alert?.(store.summary[c.key] as number) ? { color: 'var(--color-danger)' } : {}"
            >
              {{ cardValue(c, store.summary) }}
            </div>
          </RouterLink>
        </div>
      </section>
    </template>
    <ModalDialog v-if="configuring" title="Personalizar dashboard" @close="configuring = false">
      <div v-for="c in cards" :key="c.key" class="flex items-center gap-2 py-1 text-sm">
        <label class="flex flex-1 items-center gap-2">
          <input type="checkbox" :checked="!layout.hidden.includes(c.key)" @change="toggle(c.key)" />
          {{ c.label }} <span class="muted">· {{ SECTION_LABEL[c.section] }}</span>
        </label>
        <button
          type="button"
          class="btn !px-2 !py-0"
          :aria-label="`Subir ${c.label}`"
          @click="layout = moveCard(layout, c.key, -1)"
        >
          ↑
        </button>
        <button
          type="button"
          class="btn !px-2 !py-0"
          :aria-label="`Descer ${c.label}`"
          @click="layout = moveCard(layout, c.key, 1)"
        >
          ↓
        </button>
      </div>
    </ModalDialog>
  </div>
</template>
