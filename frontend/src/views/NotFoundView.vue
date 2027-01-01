<script setup lang="ts">
import PublicHelpBar from '@/components/PublicHelpBar.vue'
</script>

<template>
  <PublicHelpBar />
  <div class="px-4 py-10 text-center">
    <h2 class="mb-2 text-2xl font-bold">Página não encontrada</h2>
    <RouterLink to="/dashboard" class="link">Voltar ao dashboard</RouterLink>
  </div>
</template>
