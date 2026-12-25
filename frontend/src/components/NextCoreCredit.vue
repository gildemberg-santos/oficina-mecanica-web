<script setup lang="ts">
import { useId } from 'vue'

const gradient = useId()
</script>

<template>
  <a
    href="https://nextcore.dev.br"
    target="_blank"
    rel="noopener"
    class="muted flex min-h-11 items-center justify-center gap-2 text-xs hover:underline lg:min-h-9"
  >
    <svg class="h-5 w-5 shrink-0" viewBox="0 0 64 64" aria-hidden="true">
      <defs>
        <linearGradient :id="gradient" x1="18" y1="16" x2="46" y2="48" gradientUnits="userSpaceOnUse">
          <stop stop-color="#A9C7FF" />
          <stop offset="0.45" stop-color="#4D8DFF" />
          <stop offset="1" stop-color="#0B63F6" />
        </linearGradient>
      </defs>
      <rect width="64" height="64" rx="14" fill="#0B0B0B" />
      <path d="M19 46V18h7.6l10.8 18.6V18H45v28h-7.6L26.6 27.4V46H19Z" :fill="`url(#${gradient})`" />
    </svg>
    <span>Desenvolvido por <strong class="font-semibold">NextCore</strong></span>
  </a>
</template>
