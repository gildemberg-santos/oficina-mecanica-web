<script setup lang="ts">
import ScreenHelp from './ScreenHelp.vue'
</script>

<template>
  <!-- Fica presa no topo das telas sem menu, sem cobrir nenhum botão. -->
  <div
    class="no-print sticky top-0 z-20 flex justify-end border-b px-4 py-1"
    style="border-color: var(--color-border); background: var(--color-surface)"
  >
    <ScreenHelp />
  </div>
</template>
