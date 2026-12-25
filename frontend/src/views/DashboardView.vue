<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AppIcon from '@/components/AppIcon.vue'
import ModalDialog from '@/components/ModalDialog.vue'
import PageHeader from '@/components/PageHeader.vue'
import { useDashboardLayout } from '@/composables/useDashboardLayout'
import { type Card, cardValue, moveCard, orderedCards, SECTION_LABEL, type Section } from '@/features/dashboardCards'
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
const alerting = (c: Card) => !!c.alert?.(store.summary![c.key] as number)
onMounted(store.load)
</script>

<template>
  <div>
    <PageHeader title="Dashboard">
      <button type="button" class="btn" @click="configuring = true"><AppIcon name="settings" />Personalizar</button>
    </PageHeader>
    <p v-if="store.error" class="link-danger" role="alert">{{ store.error }}</p>
    <p v-else-if="!store.summary" class="muted">Carregando...</p>
    <template v-else>
      <section v-for="section in sections" :key="section" class="mb-6">
        <h3 v-if="visible(section).length" class="mb-3 font-semibold">{{ SECTION_LABEL[section] }}</h3>
        <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
          <RouterLink
            v-for="c in visible(section)"
            :key="c.key"
            :to="c.to(store.summary.today)"
            class="card flex flex-col justify-between gap-2 transition-shadow hover:shadow-md max-sm:!p-3"
            :style="alerting(c) ? { borderColor: 'var(--color-danger)' } : {}"
          >
            <div class="muted flex items-start justify-between gap-2 text-sm">
              {{ c.label }}
              <AppIcon :name="c.icon" :style="{ color: alerting(c) ? 'var(--color-danger)' : 'var(--link)' }" />
            </div>
            <div
              class="text-lg font-bold tabular-nums sm:text-2xl"
              :style="alerting(c) ? { color: 'var(--color-danger)' } : {}"
            >
              {{ cardValue(c, store.summary) }}
            </div>
          </RouterLink>
        </div>
      </section>
    </template>
    <ModalDialog v-if="configuring" title="Personalizar dashboard" @close="configuring = false">
      <div v-for="c in cards" :key="c.key" class="flex items-center gap-2 py-1 text-sm">
        <label class="flex min-h-11 flex-1 items-center gap-2 md:min-h-10">
          <input type="checkbox" :checked="!layout.hidden.includes(c.key)" @change="toggle(c.key)" />
          {{ c.label }} <span class="muted">· {{ SECTION_LABEL[c.section] }}</span>
        </label>
        <button
          type="button"
          class="btn w-11 !px-0 md:w-10"
          :aria-label="`Subir ${c.label}`"
          @click="layout = moveCard(layout, c.key, -1)"
        >
          ↑
        </button>
        <button
          type="button"
          class="btn w-11 !px-0 md:w-10"
          :aria-label="`Descer ${c.label}`"
          @click="layout = moveCard(layout, c.key, 1)"
        >
          ↓
        </button>
      </div>
    </ModalDialog>
  </div>
</template>
