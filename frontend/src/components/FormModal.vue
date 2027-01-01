<script setup lang="ts">
import { ref } from 'vue'
import type { ZodType, ZodTypeDef } from 'zod'
import { useAction } from '@/composables/useAction'
import { fieldErrors } from '@/features/schemas'
import type { TopicKey } from '@/help/topics'
import ModalDialog from './ModalDialog.vue'
import FormFields from './FormFields.vue'
import type { Field } from './fields'

const props = defineProps<{
  title: string
  fields: Field[]
  schema: ZodType<unknown, ZodTypeDef, unknown>
  initial: Record<string, unknown>
  submit: (value: unknown) => Promise<unknown>
  submitLabel?: string
  help?: TopicKey
}>()
const emit = defineEmits<{ close: [] }>()

const form = ref({ ...props.initial })
const errors = ref<Record<string, string>>({})
const { busy, run } = useAction()

async function onSubmit() {
  const parsed = props.schema.safeParse(form.value)
  errors.value = parsed.success ? {} : fieldErrors(parsed.error)
  if (!parsed.success) return
  if (await run(() => props.submit(parsed.data), 'Salvo com sucesso')) emit('close')
}
</script>

<template>
  <ModalDialog :title="title" :help="help" @close="emit('close')">
    <form novalidate @submit.prevent="onSubmit">
      <FormFields v-model="form" :fields="fields" :errors="errors" />
      <div class="mt-5 flex justify-end gap-2 max-sm:[&>*]:flex-1">
        <button type="button" class="btn" @click="emit('close')">Cancelar</button>
        <button class="btn btn-primary" :disabled="busy">{{ busy ? 'Salvando...' : (submitLabel ?? 'Salvar') }}</button>
      </div>
    </form>
  </ModalDialog>
</template>
