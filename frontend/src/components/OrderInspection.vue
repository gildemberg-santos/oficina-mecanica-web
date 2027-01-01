<script setup lang="ts">
import HelpPopover from './HelpPopover.vue'
import { computed, ref } from 'vue'
import { useAction } from '@/composables/useAction'
import { INSPECTION_ITEMS, itemLabel, MAX_PHOTOS, summary } from '@/features/inspection'
import { isFinal } from '@/features/labels'
import { workOrdersApi } from '@/services/endpoints'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/useUiStore'
import { useWorkOrderStore } from '@/stores/useWorkOrderStore'
import type { InspectionInput, InspectionPhoto, WorkOrder } from '@/types/models'
import { formatDate } from '@/utils/format'
import { toPhoto } from '@/utils/image'
import AppIcon from './AppIcon.vue'
import InspectionDialog from './InspectionDialog.vue'
import ModalDialog from './ModalDialog.vue'

const props = defineProps<{ order: WorkOrder }>()
const store = useWorkOrderStore()
const ui = useUiStore()
const auth = useAuthStore()
const { busy, run } = useAction()

const editing = ref(false)
const viewing = ref<InspectionPhoto | null>(null)
const photoItem = ref('')
const input = ref<HTMLInputElement>()
const inspection = computed(() => props.order.inspection)
const lines = computed(() => (inspection.value ? summary(inspection.value) : []))
const photos = computed(() => inspection.value?.photos ?? [])
/** Desligada, a vistoria já feita continua à vista, sem edição. */
const editable = computed(() => auth.hasFeature('inspection') && !isFinal(props.order.status))
const left = computed(() => MAX_PHOTOS - photos.value.length)
const url = (photo: InspectionPhoto) => workOrdersApi.photoUrl(props.order.id, photo.id)

async function save(body: InspectionInput) {
  if (await run(() => store.saveInspection(props.order.id, body), 'Vistoria salva')) editing.value = false
}
async function send() {
  const files = [...(input.value?.files ?? [])]
  // Permite escolher o mesmo arquivo de novo.
  if (input.value) input.value.value = ''
  if (!files.length) return
  if (files.length > left.value) {
    ui.notify(`Cabem mais ${left.value} foto(s) nesta vistoria. Escolha menos arquivos.`, true)
    return
  }
  const item = photoItem.value
  // Uma por vez: se uma falhar, as anteriores já estão salvas e aparecem na tela.
  const sendAll = async () => {
    for (const file of files) await store.addPhoto(props.order.id, await toPhoto(file), item)
  }
  await run(sendAll, files.length > 1 ? 'Fotos salvas' : 'Foto salva')
}
async function remove(photo: InspectionPhoto) {
  const ok = await ui.confirm({
    title: 'Remover foto',
    message: 'A foto será apagada e não poderá ser recuperada.',
    help: 'os.inspection',
  })
  if (ok && (await run(() => store.removePhoto(props.order.id, photo.id), 'Foto removida'))) viewing.value = null
}
</script>

<template>
  <section
    v-if="editable || inspection"
    class="card space-y-3 text-sm print:break-inside-avoid print:space-y-1"
    :class="{ 'no-print': !lines.length }"
    aria-labelledby="inspection-title"
  >
    <div class="flex items-center justify-between gap-2">
      <h3 id="inspection-title" class="font-semibold">Vistoria de entrada</h3>
      <HelpPopover topic="os.inspection" />
    </div>
    <div v-if="lines.length" class="space-y-1">
      <p v-for="line in lines" :key="line.label" class="whitespace-pre-line break-words">
        <strong :class="{ 'link-danger': line.alert }">{{ line.label }}:</strong> {{ line.text }}
      </p>
      <p class="muted text-xs">Conferida em {{ formatDate(inspection?.updatedAt) }}</p>
    </div>
    <p v-else class="muted">Registre como o veículo chegou, antes de começar o serviço.</p>
    <p v-if="lines.length" class="hidden pt-6 print:block">
      Ciente do estado do veículo na entrada: ______________________________
    </p>

    <ul v-if="photos.length" class="no-print grid grid-cols-3 gap-2 sm:grid-cols-4 xl:grid-cols-3">
      <li v-for="(photo, index) in photos" :key="photo.id">
        <button
          type="button"
          class="block w-full"
          :aria-label="`Ampliar foto ${index + 1}: ${itemLabel(photo.item)}`"
          @click="viewing = photo"
        >
          <img
            :src="url(photo)"
            alt=""
            loading="lazy"
            class="aspect-square w-full rounded-lg object-cover"
            style="background: var(--color-surface-2)"
          />
          <span class="muted mt-0.5 block text-xs">{{ itemLabel(photo.item) }}</span>
        </button>
      </li>
    </ul>

    <div v-if="editable" class="no-print space-y-3">
      <button type="button" class="btn w-full" :disabled="busy" @click="editing = true">
        <AppIcon name="clipboard" />{{ lines.length ? 'Editar vistoria' : 'Preencher vistoria' }}
      </button>
      <template v-if="left > 0">
        <label class="block"
          >Foto de
          <select v-model="photoItem" name="photoItem" class="input">
            <option value="">Foto geral</option>
            <option v-for="i in INSPECTION_ITEMS" :key="i.code" :value="i.code">{{ i.label }}</option>
          </select>
        </label>
        <input
          ref="input"
          type="file"
          accept="image/*"
          multiple
          class="hidden"
          aria-label="Arquivos das fotos"
          @change="send"
        />
        <button type="button" class="btn w-full" :disabled="busy" @click="input?.click()">
          <AppIcon name="camera" />{{ busy ? 'Aguarde...' : 'Adicionar fotos' }}
        </button>
      </template>
      <p class="muted text-xs">{{ photos.length }} de {{ MAX_PHOTOS }} fotos</p>
    </div>

    <InspectionDialog v-if="editing" :inspection="inspection" :busy="busy" @save="save" @close="editing = false" />
    <ModalDialog v-if="viewing" :title="itemLabel(viewing.item)" help="os.inspection" wide @close="viewing = null">
      <img :src="url(viewing)" :alt="itemLabel(viewing.item)" class="mx-auto max-h-[70dvh] rounded-lg" />
      <div class="mt-3 flex flex-wrap items-center justify-between gap-3">
        <p class="muted text-sm">Enviada em {{ formatDate(viewing.createdAt) }}</p>
        <button v-if="editable" type="button" class="btn btn-danger" :disabled="busy" @click="remove(viewing)">
          Remover foto
        </button>
      </div>
    </ModalDialog>
  </section>
</template>
