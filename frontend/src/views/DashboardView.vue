<script setup lang="ts">
import HelpPopover from '@/components/HelpPopover.vue'
import { computed, onMounted, ref } from 'vue'
import AppIcon from '@/components/AppIcon.vue'
import BarList from '@/components/BarList.vue'
import ChartState from '@/components/ChartState.vue'
import ColumnChart from '@/components/ColumnChart.vue'
import ModalDialog from '@/components/ModalDialog.vue'
import PageHeader from '@/components/PageHeader.vue'
import { useDashboardLayout } from '@/composables/useDashboardLayout'
import { type Card, cardValue, moveCard, orderedCards, SECTION_LABEL, type Section } from '@/features/dashboardCards'
import {
  CHARTS,
  type ChartKey,
  mixParts,
  monthColumns,
  receivableBars,
  revenueChange,
  workshopBars,
} from '@/features/dashboardCharts'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore } from '@/stores/useDashboardStore'
import { formatMoney } from '@/utils/format'

const store = useDashboardStore()
const auth = useAuthStore()
const layout = useDashboardLayout()
const configuring = ref(false)
const sections = Object.keys(SECTION_LABEL) as Section[]
const cards = computed(() => orderedCards(layout.value).filter((c) => auth.isOwner || !c.ownerOnly))
const charts = computed(() => CHARTS.filter((c) => auth.isOwner || !c.ownerOnly))
const shown = (key: ChartKey) => charts.value.some((c) => c.key === key) && !layout.value.hidden.includes(key)
// Se o gráfico de dinheiro falhar, os cartões que ele substituiria continuam na tela.
const replaced = computed(() =>
  charts.value
    .filter((c) => shown(c.key) && !(c.ownerOnly && store.chartsError))
    .flatMap((c) => c.replaces as string[]),
)
const visible = (section: Section) =>
  cards.value.filter(
    (c) => c.section === section && !layout.value.hidden.includes(c.key) && !replaced.value.includes(c.key),
  )
const workshop = computed(() => workshopBars(store.summary!))
const inWorkshop = computed(() => workshop.value.reduce((sum, b) => sum + b.value, 0))

const series = [
  { label: 'Faturamento', color: 'var(--link)' },
  { label: 'Despesas', color: 'var(--color-warning)' },
]
const change = computed(() =>
  auth.isOwner && store.charts ? revenueChange(store.summary!.revenueMonthCents, store.charts) : null,
)
const mix = computed(() => (store.charts ? mixParts(store.charts) : []))
const hasMonths = computed(() => store.charts?.months.some((m) => m.revenueCents || m.expensesCents))

function toggle(key: string) {
  const hidden = layout.value.hidden
  layout.value.hidden = hidden.includes(key) ? hidden.filter((k) => k !== key) : [...hidden, key]
}
const alerting = (c: Card) => !!c.alert?.(store.summary![c.key] as number)
onMounted(() => {
  store.load()
  if (auth.isOwner) store.loadCharts()
})
</script>

<template>
  <div>
    <PageHeader title="Dashboard">
      <HelpPopover class="self-center" topic="dash.customize" />
      <button type="button" class="btn" @click="configuring = true"><AppIcon name="settings" />Personalizar</button>
    </PageHeader>
    <p v-if="store.error" class="link-danger" role="alert">{{ store.error }}</p>
    <p v-else-if="!store.summary" class="muted">Carregando...</p>
    <template v-else>
      <section v-for="section in sections" :key="section" class="mb-6">
        <div v-if="visible(section).length" class="mb-3 flex items-center gap-1">
          <h3 class="font-semibold">{{ SECTION_LABEL[section] }}</h3>
          <HelpPopover :topic="`dash.${section}`" />
        </div>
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
            <div
              v-if="c.key === 'revenueMonthCents' && change"
              class="text-xs font-medium"
              :class="{ muted: !change.percent }"
              :style="
                change.percent ? { color: change.percent > 0 ? 'var(--color-success)' : 'var(--color-danger)' } : {}
              "
            >
              {{ change.text }}
            </div>
          </RouterLink>
        </div>
      </section>
      <div v-if="charts.some((c) => shown(c.key))" class="mb-6 grid gap-3 lg:grid-cols-2">
        <section v-if="shown('chartWorkshop')" class="card min-w-0" aria-labelledby="chart-workshop">
          <div class="mb-3 flex items-center justify-between gap-2">
            <h3 id="chart-workshop" class="font-semibold">Ordens de serviço no pátio</h3>
            <HelpPopover topic="dash.workshop" />
          </div>
          <BarList v-if="inWorkshop" :items="workshop" />
          <p v-else class="muted text-sm">Nenhuma OS no pátio.</p>
        </section>
        <section v-if="shown('chartReceivables')" class="card min-w-0" aria-labelledby="chart-receivables">
          <div class="mb-3 flex flex-wrap items-baseline justify-between gap-x-4">
            <div class="flex items-center gap-1">
              <h3 id="chart-receivables" class="font-semibold">A receber por vencimento</h3>
              <HelpPopover topic="dash.receivables" />
            </div>
            <RouterLink v-if="store.charts" to="/receivables" class="link">
              Total: {{ formatMoney(store.charts.receivablesByDue.totalCents) }}
            </RouterLink>
          </div>
          <ChartState v-if="!store.charts" />
          <BarList v-else-if="store.charts.receivablesByDue.totalCents" :items="receivableBars(store.charts)" />
          <p v-else class="muted text-sm">Nada a receber.</p>
        </section>
        <section v-if="shown('chartMonths')" class="card min-w-0" aria-labelledby="chart-months">
          <div class="mb-3 flex items-center justify-between gap-2">
            <h3 id="chart-months" class="font-semibold">Faturamento e despesas por mês</h3>
            <HelpPopover topic="dash.months" />
          </div>
          <ChartState v-if="!store.charts" />
          <ColumnChart v-else-if="hasMonths" :series="series" :items="monthColumns(store.charts)" />
          <p v-else class="muted text-sm">Nenhum movimento nos últimos 6 meses.</p>
        </section>
        <section v-if="shown('chartMix')" class="card min-w-0" aria-labelledby="chart-mix">
          <div class="mb-3 flex items-center justify-between gap-2">
            <h3 id="chart-mix" class="font-semibold">Peças e serviços nas OS entregues no mês</h3>
            <HelpPopover topic="dash.mix" />
          </div>
          <ChartState v-if="!store.charts" />
          <template v-else-if="mix.some((p) => p.value)">
            <div aria-hidden="true" class="mb-3 flex h-3 gap-0.5 overflow-hidden rounded-md">
              <span v-for="p in mix" :key="p.label" :style="{ flex: `${p.value} 1 0`, background: p.color }" />
            </div>
            <ul class="space-y-1 text-sm">
              <li v-for="p in mix" :key="p.label" class="flex items-center gap-2">
                <span aria-hidden="true" class="size-2.5 rounded-sm" :style="{ background: p.color }" />
                <span class="flex-1">{{ p.label }}</span>
                <strong class="tabular-nums">{{ formatMoney(p.value) }}</strong>
                <span class="muted w-10 text-right tabular-nums">{{ p.percent }}%</span>
              </li>
            </ul>
            <p class="muted mt-3 text-sm">
              Inclui o que ainda está parcelado, por isso difere do faturamento, que conta só o que entrou no caixa.
            </p>
          </template>
          <p v-else class="muted text-sm">Nenhuma OS entregue no mês.</p>
        </section>
      </div>
    </template>
    <ModalDialog v-if="configuring" title="Personalizar dashboard" help="dash.customize" @close="configuring = false">
      <label v-for="c in charts" :key="c.key" class="flex min-h-11 items-center gap-2 py-1 text-sm md:min-h-10">
        <input type="checkbox" :checked="!layout.hidden.includes(c.key)" @change="toggle(c.key)" />
        {{ c.label }} <span class="muted">· Gráfico</span>
      </label>
      <div v-for="c in cards" :key="c.key" class="flex items-center gap-2 py-1 text-sm">
        <label class="flex min-h-11 flex-1 items-center gap-2 md:min-h-10">
          <input type="checkbox" :checked="!layout.hidden.includes(c.key)" @change="toggle(c.key)" />
          {{ c.label }}
          <span class="muted"
            >· {{ SECTION_LABEL[c.section] }}{{ replaced.includes(c.key) ? ' · no gráfico' : '' }}</span
          >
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
