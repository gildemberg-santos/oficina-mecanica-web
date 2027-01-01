<script setup lang="ts">
import HelpPopover from './HelpPopover.vue'
import { ref } from 'vue'
import { useAction } from '@/composables/useAction'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/useUiStore'
import { toLogo } from '@/utils/image'

const auth = useAuthStore()
const ui = useUiStore()
const { busy, run } = useAction()
const input = ref<HTMLInputElement>()

async function send() {
  const file = input.value?.files?.[0]
  if (file) await run(async () => auth.setLogo(await toLogo(file)), 'Logo salva')
  // Permite escolher o mesmo arquivo de novo.
  if (input.value) input.value.value = ''
}
async function remove() {
  const ok = await ui.confirm({
    title: 'Remover logo',
    message: 'A impressão da OS voltará a sair sem logo.',
    help: 'settings.logo',
  })
  if (ok) await run(auth.removeLogo, 'Logo removida')
}
</script>

<template>
  <div class="card flex flex-wrap items-center justify-between gap-3 text-sm">
    <div>
      <div class="flex items-center gap-1">
        <h3 class="font-semibold">Logo da empresa</h3>
        <HelpPopover topic="settings.logo" />
      </div>
      <!-- Fundo branco: é como a logo sai no papel, mesmo no modo escuro. -->
      <img
        v-if="auth.logoUrl"
        :src="auth.logoUrl"
        alt="Logo da empresa"
        class="my-2 max-h-20 max-w-60 rounded bg-white p-1"
      />
      <p class="muted">Sai no topo da impressão da OS. Use uma imagem PNG, JPG ou WebP.</p>
    </div>
    <div class="flex gap-2">
      <input
        ref="input"
        type="file"
        accept="image/png,image/jpeg,image/webp"
        class="hidden"
        aria-label="Arquivo da logo"
        @change="send"
      />
      <button type="button" class="btn" :disabled="busy" @click="input?.click()">
        {{ auth.logoUrl ? 'Trocar logo' : 'Enviar logo' }}
      </button>
      <button v-if="auth.logoUrl" type="button" class="btn btn-danger" :disabled="busy" @click="remove">Remover</button>
    </div>
  </div>
</template>
