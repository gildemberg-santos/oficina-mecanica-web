<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { dashboardApi } from '@/services/modules'

const loading = ref(true)
const error = ref('')
const s = ref<any>(null)

onMounted(async () => {
  try { s.value = (await dashboardApi.summary()).data }
  catch (e: any) { error.value = e?.error?.message || 'Não foi possível carregar o dashboard' }
  finally { loading.value = false }
})

function money(cents: number) {
  return new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format((cents || 0) / 100)
}
</script>
<template>
  <div>
    <h2 class="text-2xl font-bold mb-4">Dashboard</h2>
    <p v-if="loading" class="text-slate-500">Carregando...</p>
    <p v-else-if="error" class="text-red-600">{{ error }}</p>
    <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <div class="rounded-lg border bg-white p-4"><div class="text-sm text-slate-500">OS abertas</div><div class="mt-2 text-2xl font-semibold">{{ s.openWorkOrders }}</div></div>
      <div class="rounded-lg border bg-white p-4"><div class="text-sm text-slate-500">Em andamento</div><div class="mt-2 text-2xl font-semibold">{{ s.inProgressWorkOrders }}</div></div>
      <div class="rounded-lg border bg-white p-4"><div class="text-sm text-slate-500">Prontas</div><div class="mt-2 text-2xl font-semibold">{{ s.readyWorkOrders }}</div></div>
      <div class="rounded-lg border bg-white p-4"><div class="text-sm text-slate-500">Aguardando peça</div><div class="mt-2 text-2xl font-semibold">{{ s.waitingPartsWorkOrders }}</div></div>
      <div class="rounded-lg border bg-white p-4"><div class="text-sm text-slate-500">Entregues hoje</div><div class="mt-2 text-2xl font-semibold">{{ s.deliveredTodayWorkOrders }}</div></div>
      <div class="rounded-lg border bg-white p-4"><div class="text-sm text-slate-500">Faturamento do dia</div><div class="mt-2 text-2xl font-semibold">{{ money(s.revenueDayCents) }}</div></div>
      <div class="rounded-lg border bg-white p-4"><div class="text-sm text-slate-500">Faturamento do mês</div><div class="mt-2 text-2xl font-semibold">{{ money(s.revenueMonthCents) }}</div></div>
      <div class="rounded-lg border bg-white p-4"><div class="text-sm text-slate-500">Despesas do mês</div><div class="mt-2 text-2xl font-semibold">{{ money(s.expensesMonthCents) }}</div></div>
      <div class="rounded-lg border bg-white p-4"><div class="text-sm text-slate-500">Clientes</div><div class="mt-2 text-2xl font-semibold">{{ s.totalClients }}</div></div>
      <div class="rounded-lg border bg-white p-4"><div class="text-sm text-slate-500">Veículos</div><div class="mt-2 text-2xl font-semibold">{{ s.totalVehicles }}</div></div>
      <div class="rounded-lg border bg-white p-4"><div class="text-sm text-slate-500">Produtos</div><div class="mt-2 text-2xl font-semibold">{{ s.totalProducts }}</div></div>
      <div class="rounded-lg border bg-white p-4"><div class="text-sm text-slate-500">Estoque baixo</div><div class="mt-2 text-2xl font-semibold" :class="s.lowStockProducts>0 ? 'text-amber-600':''">{{ s.lowStockProducts }}</div></div>
    </div>
  </div>
</template>
