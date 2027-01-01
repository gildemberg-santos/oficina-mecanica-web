<script setup lang="ts">
import { useDashboardStore } from '@/stores/useDashboardStore'

/** Carregamento ou falha dos gráficos que dependem de `GET /dashboard/charts`. */
const store = useDashboardStore()
</script>

<template>
  <div v-if="store.chartsError" role="alert">
    <p class="link-danger">Não foi possível carregar o gráfico. {{ store.chartsError }}</p>
    <button type="button" class="btn mt-2" @click="store.loadCharts">Tentar de novo</button>
  </div>
  <p v-else class="muted text-sm" role="status">Carregando...</p>
</template>
