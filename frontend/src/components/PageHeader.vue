<script setup lang="ts">
import type { TopicKey } from '@/help/topics'
import HelpPopover from './HelpPopover.vue'

defineProps<{ title: string; help?: TopicKey }>()
</script>

<template>
  <div class="mb-4 flex flex-wrap items-center justify-between gap-3 md:mb-5">
    <div class="flex items-center gap-1">
      <h2 class="page-title">{{ title }}</h2>
      <HelpPopover v-if="help" :topic="help" />
    </div>
    <div v-if="$slots.default" class="flex flex-wrap gap-2"><slot /></div>
  </div>
</template>
