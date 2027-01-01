<script setup lang="ts">
import type { MessagePreview } from '@/types/models'
import AppIcon from './AppIcon.vue'
import ModalDialog from './ModalDialog.vue'

defineProps<{ preview: MessagePreview; busy: boolean }>()
const emit = defineEmits<{ send: []; close: [] }>()
</script>

<template>
  <ModalDialog title="Mensagem para o cliente" help="os.message" @close="emit('close')">
    <div class="space-y-3 text-sm">
      <p><strong>Para:</strong> +{{ preview.to }}</p>
      <p class="card whitespace-pre-line break-words" data-testid="message-text">{{ preview.text }}</p>
      <template v-if="preview.url">
        <p class="muted">O WhatsApp abre com o texto pronto. Você ainda pode editar antes de enviar.</p>
        <!-- Link de verdade, e não window.open: o navegador não o bloqueia como pop-up. -->
        <a
          :href="preview.url"
          target="_blank"
          rel="noopener noreferrer"
          class="btn btn-primary w-full"
          @click="emit('send')"
        >
          <AppIcon name="message" />Abrir WhatsApp
        </a>
      </template>
      <button v-else type="button" class="btn btn-primary w-full" :disabled="busy" @click="emit('send')">
        <AppIcon name="message" />Enviar mensagem
      </button>
    </div>
  </ModalDialog>
</template>
