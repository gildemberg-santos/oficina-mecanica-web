<script setup lang="ts">
defineProps<{ title: string }>()
</script>

<template>
  <div class="mb-4 flex flex-wrap items-center justify-between gap-3 md:mb-5">
    <h2 class="page-title">{{ title }}</h2>
    <div v-if="$slots.default" class="flex flex-wrap gap-2"><slot /></div>
  </div>
</template>
