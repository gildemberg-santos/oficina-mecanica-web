<script setup lang="ts">
import HelpPopover from './HelpPopover.vue'
import { computed } from 'vue'
import { useAction } from '@/composables/useAction'
import type { ApprovalLink } from '@/types/models'
import { formatDate } from '@/utils/format'

const props = defineProps<{
  link?: ApprovalLink | null
  /** Versão atual do orçamento. */
  version: string
  /** Endereço recém-gerado; vazio ao reabrir a tela, porque o servidor não guarda o token. */
  url: string
  busy: boolean
}>()
const emit = defineEmits<{ create: []; revoke: [] }>()
const { run } = useAction()
const active = computed(() => props.link?.orderUpdatedAt === props.version)

const copy = () =>
  run(async () => {
    try {
      await navigator.clipboard.writeText(props.url)
    } catch {
      throw new Error('Não foi possível copiar. Selecione o link e copie.')
    }
  }, 'Link copiado')
</script>

<template>
  <section class="card space-y-3 text-sm" aria-labelledby="approval-link-title">
    <div class="flex items-center justify-between gap-2">
      <h3 id="approval-link-title" class="font-semibold">Aprovação pelo cliente</h3>
      <HelpPopover topic="os.link" />
    </div>
    <p class="muted">
      O cliente abre o link no celular, escolhe os itens e responde sem login. Quem tiver o link pode responder.
    </p>
    <p v-if="link && !active" class="link-danger" role="alert">
      O orçamento mudou e o link enviado não vale mais. Gere outro.
    </p>
    <p v-else-if="link">Link ativo desde {{ formatDate(link.createdAt) }}.</p>
    <label v-if="url && active" class="block"
      >Link para enviar
      <input class="input" readonly :value="url" @focus="($event.target as HTMLInputElement).select()" />
    </label>
    <div class="flex flex-wrap gap-2 max-sm:[&>*]:flex-1">
      <button v-if="url && active" type="button" class="btn btn-primary" @click="copy">Copiar link</button>
      <button v-else type="button" class="btn" :disabled="busy" @click="emit('create')">
        {{ link ? 'Gerar outro link' : 'Gerar link' }}
      </button>
      <button v-if="link" type="button" class="btn btn-danger" :disabled="busy" @click="emit('revoke')">
        Cancelar link
      </button>
    </div>
  </section>
</template>
