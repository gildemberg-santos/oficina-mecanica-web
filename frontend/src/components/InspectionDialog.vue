<script setup lang="ts">
import { reactive } from 'vue'
import { FUEL_LABEL, fromForm, INSPECTION_ITEMS, STATE_LABEL, toForm } from '@/features/inspection'
import type { Inspection, InspectionInput } from '@/types/models'
import ModalDialog from './ModalDialog.vue'

const props = defineProps<{ inspection?: Inspection; busy: boolean }>()
const emit = defineEmits<{ save: [input: InspectionInput]; close: [] }>()
const form = reactive(toForm(props.inspection))
</script>

<template>
  <ModalDialog title="Vistoria de entrada" help="os.inspection.form" @close="emit('close')">
    <form class="space-y-4 text-sm" @submit.prevent="emit('save', fromForm(form))">
      <label class="block"
        >Combustível
        <select v-model="form.fuel" name="fuel" class="input">
          <option value="">Não conferido</option>
          <option v-for="(label, value) in FUEL_LABEL" :key="value" :value="value">{{ label }}</option>
        </select>
      </label>
      <p class="muted">Marque o que foi conferido. O que ficar sem resposta não aparece na OS.</p>
      <fieldset v-for="{ code, label } in INSPECTION_ITEMS" :key="code" :aria-label="label">
        <div class="flex flex-wrap items-center justify-between gap-x-4">
          <span class="font-medium" aria-hidden="true">{{ label }}</span>
          <button
            v-if="form.items[code].state"
            type="button"
            class="link ml-auto"
            :aria-label="`Limpar resposta: ${label}`"
            @click="form.items[code] = { state: '', note: '' }"
          >
            Limpar
          </button>
          <div class="flex gap-4">
            <label
              v-for="(text, state) in STATE_LABEL"
              :key="state"
              class="flex min-h-11 items-center gap-1.5 md:min-h-8"
            >
              <input v-model="form.items[code].state" type="radio" :name="code" :value="state" />{{ text }}
            </label>
          </div>
        </div>
        <input
          v-if="form.items[code].state === 'avaria' || form.items[code].note"
          v-model="form.items[code].note"
          class="input"
          maxlength="200"
          :aria-label="`Observação: ${label}`"
          placeholder="O que foi visto. Ex.: risco na porta direita"
        />
      </fieldset>
      <label class="block"
        >Pertences deixados no veículo
        <textarea v-model="form.belongings" name="belongings" class="input" rows="2" maxlength="500" />
      </label>
      <label class="block"
        >Observações
        <textarea v-model="form.notes" name="inspectionNotes" class="input" rows="2" maxlength="500" />
      </label>
      <button type="submit" class="btn btn-primary w-full" :disabled="busy">Salvar vistoria</button>
    </form>
  </ModalDialog>
</template>
