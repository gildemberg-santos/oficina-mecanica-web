<script setup lang="ts">
import AppIcon from './AppIcon.vue'

// Ao filtrar ou paginar, a lista anterior fica esmaecida em vez de sumir e a tela pular.
defineProps<{ loading: boolean; error: string; empty: boolean; emptyText: string }>()
</script>

<template>
  <div v-if="error && !loading" class="card flex items-center gap-3" role="alert">
    <AppIcon name="alert" class="link-danger" />
    <p class="link-danger">{{ error }}</p>
  </div>
  <div v-else-if="loading && empty" class="card space-y-4" role="status">
    <span class="sr-only">Carregando...</span>
    <div v-for="n in 5" :key="n" class="h-5 animate-pulse rounded" style="background: var(--color-surface-2)" />
  </div>
  <div v-else-if="empty" class="card muted flex flex-col items-center gap-2 !py-10 text-center text-sm">
    <AppIcon name="search" class="!h-7 !w-7" />
    <p>{{ emptyText }}</p>
  </div>
  <div v-else :class="{ 'pointer-events-none opacity-50': loading }" :aria-busy="loading" :inert="loading || undefined">
    <slot />
  </div>
</template>
