<script setup lang="ts">
defineProps<{ loading: boolean; error: string; empty: boolean; emptyText: string }>()
</script>

<template>
  <p v-if="loading" class="muted py-4">Carregando...</p>
  <p v-else-if="error" class="link-danger py-4" role="alert">{{ error }}</p>
  <p v-else-if="empty" class="muted py-4">{{ emptyText }}</p>
  <slot v-else />
</template>
