<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useAction } from '@/composables/useAction'
import { featuresApi } from '@/services/endpoints'
import type { CompanyOverview, FeatureStatus } from '@/types/models'
import ModalDialog from './ModalDialog.vue'

/** Funcionalidades ligadas e desligadas pelo administrador (ADR 0013): sem empresa, a chave geral; com ela, as exceções. */
const props = defineProps<{ company?: CompanyOverview }>()
const emit = defineEmits<{ saved: []; close: [] }>()
const { busy, run } = useAction()
const features = ref<FeatureStatus[] | null>(null)
const failed = ref(false)
/** Escolha de cada uma; vazia segue a chave geral. */
const choices = reactive<Record<string, '' | 'on' | 'off'>>({})
const state = (on: boolean) => (on ? 'on' : 'off')

async function load() {
  failed.value = !(await run(async () => {
    const list = await featuresApi.list()
    for (const f of list) {
      const own = props.company?.featureOverrides[f.key]
      choices[f.key] = props.company ? (own === undefined ? '' : state(own)) : state(f.enabled)
    }
    features.value = list
  }))
}
onMounted(load)

async function saveAll() {
  if (props.company) {
    const own = Object.entries(choices).filter(([, choice]) => choice)
    await featuresApi.setCompany(
      props.company.id,
      Object.fromEntries(own.map(([key, choice]) => [key, choice === 'on'])),
    )
    return
  }
  for (const f of features.value!) {
    const on = choices[f.key] === 'on'
    if (on === f.enabled) continue
    await featuresApi.set(f.key, on)
    // Se a próxima falhar, tentar de novo não repete esta.
    f.enabled = on
  }
}
async function save() {
  if (await run(saveAll, 'Funcionalidades salvas')) emit('saved')
}
</script>

<template>
  <ModalDialog
    :title="company ? `Funcionalidades: ${company.name}` : 'Funcionalidades'"
    help="companies.features"
    @close="emit('close')"
  >
    <form class="space-y-4 text-sm" novalidate @submit.prevent="save">
      <p v-if="company">A escolha desta empresa vale mais que a chave geral.</p>
      <p v-else>Vale para todas as empresas, menos as que têm uma escolha própria.</p>
      <template v-if="failed">
        <p class="link-danger" role="alert">Não foi possível carregar as funcionalidades.</p>
        <button type="button" class="btn" :disabled="busy" @click="load">Tentar de novo</button>
      </template>
      <p v-else-if="!features" class="muted">Carregando...</p>
      <template v-else>
        <label
          v-for="f in features"
          :key="f.key"
          class="flex min-h-11 flex-wrap items-center justify-between gap-x-4 gap-y-1"
        >
          <span class="min-w-0 flex-1 basis-56">
            <span class="block font-medium">{{ f.name }}</span>
            <span class="muted block">{{ f.description }}</span>
          </span>
          <select
            v-if="company"
            v-model="choices[f.key]"
            :name="f.key"
            class="input !w-60 max-sm:!w-full"
            :aria-label="f.name"
          >
            <option value="">Seguir a geral ({{ f.enabled ? 'ligada' : 'desligada' }})</option>
            <option value="on">Ligada</option>
            <option value="off">Desligada</option>
          </select>
          <select v-else v-model="choices[f.key]" :name="f.key" class="input !w-48" :aria-label="f.name">
            <option value="on">Ligada</option>
            <option value="off">Desligada</option>
          </select>
        </label>
        <p class="muted">Desligar não apaga nada, e o que já começou vai até o fim.</p>
      </template>
      <div class="flex justify-end gap-2 max-sm:[&>*]:flex-1">
        <button type="button" class="btn" @click="emit('close')">Cancelar</button>
        <button class="btn btn-primary" :disabled="busy || !features">Salvar</button>
      </div>
    </form>
  </ModalDialog>
</template>
