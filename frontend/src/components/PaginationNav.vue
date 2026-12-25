<script setup lang="ts">
import { computed } from 'vue'
import { PAGE_SIZE } from '@/stores/pagedList'

const props = defineProps<{ page: number; total: number; loading: boolean }>()
const emit = defineEmits<{ go: [page: number] }>()
const pages = computed(() => Math.ceil(props.total / PAGE_SIZE))
</script>

<template>
  <nav
    v-if="pages > 1"
    class="mt-4 flex items-center justify-between gap-3 sm:justify-center text-sm"
    aria-label="Páginas"
  >
    <button type="button" class="btn" :disabled="loading || page <= 1" @click="emit('go', page - 1)">Anterior</button>
    <span class="muted text-center" aria-live="polite">Página {{ page }} de {{ pages }} · {{ total }} registros</span>
    <button type="button" class="btn" :disabled="loading || page >= pages" @click="emit('go', page + 1)">
      Próxima
    </button>
  </nav>
</template>
