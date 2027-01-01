<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import HelpPopover from '@/components/HelpPopover.vue'
import NextCoreCredit from '@/components/NextCoreCredit.vue'
import PublicHelpBar from '@/components/PublicHelpBar.vue'
import { useAction } from '@/composables/useAction'
import { usePublicBudgetStore } from '@/stores/usePublicBudgetStore'
import { useUiStore } from '@/stores/useUiStore'
import type { BudgetDecision, PublicBudgetState } from '@/types/models'
import { formatDate, formatDay, formatMoney, formatPlate, formatQuantity } from '@/utils/format'

const RESULT: Record<BudgetDecision['result'], string> = {
  aprovado: 'Orçamento aprovado',
  aprovado_parcial: 'Orçamento aprovado em parte',
  recusado: 'Orçamento recusado',
}
const CLOSED: Record<Exclude<PublicBudgetState, 'pendente' | 'respondido'>, string> = {
  vencido: 'Este orçamento venceu. Peça um novo à oficina.',
  alterado: 'A oficina alterou este orçamento. Peça o novo link.',
  encerrado: 'Este orçamento foi encerrado pela oficina.',
}

const route = useRoute()
const store = usePublicBudgetStore()
const ui = useUiStore()
const { busy, run } = useAction()
const token = computed(() => route.hash.slice(1))
const budget = computed(() => store.budget)
const items = computed(() => budget.value?.items ?? [])
const picked = ref<number[]>([])
const note = ref('')
const total = computed(() => picked.value.reduce((sum, index) => sum + (items.value[index]?.totalCents ?? 0), 0))
const all = computed(() => picked.value.length === items.value.length)

// Abrir outro link na mesma aba só muda o #, sem recarregar a página.
watch(token, (value) => store.open(value), { immediate: true })
watch(items, () => (picked.value = items.value.map((_, index) => index)))

async function answer(send: () => Promise<void>) {
  // Se falhar, o orçamento pode ter mudado, vencido ou já ter resposta: mostra a situação atual.
  if (!(await run(send))) await store.open(token.value)
}
async function approve() {
  const message = all.value
    ? `Você autoriza o serviço por ${formatMoney(total.value)}.`
    : `Você autoriza ${picked.value.length} de ${items.value.length} itens, por ${formatMoney(total.value)}. Os outros ficam de fora.`
  if (await ui.confirm({ title: 'Aprovar orçamento', message, help: 'public.answer' }))
    await answer(() => store.approve(token.value, [...picked.value], note.value))
}
async function refuse() {
  const message = 'Nenhum item será feito e o orçamento será encerrado.'
  if (await ui.confirm({ title: 'Recusar orçamento', message, help: 'public.answer' }))
    await answer(() => store.refuse(token.value, note.value))
}
</script>

<template>
  <div class="brand-backdrop min-h-screen">
    <PublicHelpBar />
    <main class="mx-auto box-content max-w-xl space-y-4 p-4">
      <p v-if="store.loading" class="card muted" role="status">Carregando...</p>
      <div v-else-if="store.error" class="card space-y-3">
        <p role="alert">{{ store.error }}</p>
        <div class="flex items-center gap-2">
          <button type="button" class="btn" @click="store.open(token)">Tentar de novo</button>
          <HelpPopover topic="public.error" />
        </div>
      </div>
      <template v-else-if="budget">
        <header class="card space-y-1">
          <p class="muted text-sm">{{ budget.companyName }}</p>
          <div class="flex items-center gap-1">
            <h1 class="page-title">Orçamento nº {{ budget.number }}</h1>
            <HelpPopover topic="public.budget" />
          </div>
          <p v-if="budget.vehicleName || budget.vehiclePlate" class="text-sm">
            {{ [budget.vehicleName, formatPlate(budget.vehiclePlate ?? '')].filter(Boolean).join(' - ') }}
          </p>
          <p v-if="budget.validUntil" class="text-sm">Válido até {{ formatDay(budget.validUntil) }}</p>
        </header>

        <section v-if="budget.state === 'pendente'" class="card space-y-3" aria-labelledby="items-title">
          <div class="flex items-center justify-between gap-2">
            <h2 id="items-title" class="font-semibold">Escolha o que aprovar</h2>
            <HelpPopover topic="public.items" />
          </div>
          <p class="muted text-sm">Desmarque o que não quer fazer agora.</p>
          <label
            v-for="(item, index) in items"
            :key="index"
            class="flex min-h-11 items-start gap-3 border-t pt-3"
            style="border-color: var(--color-border)"
          >
            <input v-model="picked" type="checkbox" :value="index" :disabled="busy" />
            <span class="min-w-0 flex-1 break-words">
              {{ item.description }}
              <span class="muted block text-sm">
                {{ item.type === 'produto' ? 'Peça' : 'Serviço' }} · {{ formatQuantity(item.quantity) }} ×
                {{ formatMoney(item.unitPriceCents) }}
              </span>
            </span>
            <span class="num font-medium">{{ formatMoney(item.totalCents) }}</span>
          </label>
          <p class="flex justify-between text-lg font-bold" data-testid="public-total">
            <span>Total aprovado</span><span class="num">{{ formatMoney(total) }}</span>
          </p>
          <div class="with-help">
            <label class="block text-sm"
              >Recado para a oficina (opcional)
              <input v-model="note" class="input" maxlength="200" />
            </label>
            <HelpPopover topic="public.note" />
          </div>
          <div class="flex justify-end">
            <HelpPopover topic="public.answer" label="Aprovar ou recusar: como funciona" />
          </div>
          <button type="button" class="btn btn-primary w-full" :disabled="busy || !picked.length" @click="approve">
            {{ all ? 'Aprovar tudo' : 'Aprovar itens marcados' }}
          </button>
          <button type="button" class="btn btn-danger w-full" :disabled="busy" @click="refuse">
            Recusar orçamento
          </button>
        </section>
        <section v-else class="card space-y-1" role="status">
          <div class="flex justify-end">
            <HelpPopover topic="public.closed" label="O que isso significa" />
          </div>
          <template v-if="budget.state === 'respondido'">
            <h2 class="font-semibold">{{ RESULT[budget.result!] }}</h2>
            <p class="text-sm">Resposta registrada em {{ formatDate(budget.answeredAt) }}.</p>
            <p class="muted text-sm">Para mudar algo, fale com a oficina.</p>
          </template>
          <p v-else>{{ CLOSED[budget.state] }}</p>
        </section>

        <p v-if="budget.companyPhone" class="text-center text-sm">
          Dúvidas? Fale com a oficina:
          <span class="inline-block whitespace-nowrap">
            <a class="link" :href="`tel:${budget.companyPhone.replace(/[^\d+]/g, '')}`">{{ budget.companyPhone }}</a>
            <HelpPopover topic="public.phone" />
          </span>
        </p>
      </template>
      <NextCoreCredit />
    </main>
  </div>
</template>
