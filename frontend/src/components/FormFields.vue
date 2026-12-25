<script setup lang="ts">
import type { Field } from './fields'

defineProps<{ fields: Field[]; errors: Record<string, string> }>()
// eslint-disable-next-line @typescript-eslint/no-explicit-any
const model = defineModel<Record<string, any>>({ required: true })
</script>

<template>
  <div class="grid gap-4 sm:grid-cols-2">
    <label v-for="f in fields" :key="f.key" class="block text-sm" :class="{ 'sm:col-span-2': f.wide }">
      <span class="block font-medium">{{ f.label }}<span v-if="f.required"> *</span></span>
      <select v-if="f.type === 'select'" v-model="model[f.key]" class="input" :name="f.key">
        <option v-for="o in f.options" :key="o.value" :value="o.value">{{ o.label }}</option>
      </select>
      <textarea v-else-if="f.type === 'textarea'" v-model="model[f.key]" class="input" :name="f.key" rows="3" />
      <input v-else-if="f.type === 'checkbox'" v-model="model[f.key]" type="checkbox" class="mt-2" :name="f.key" />
      <input
        v-else
        v-model="model[f.key]"
        class="input"
        :name="f.key"
        :type="f.type ?? 'text'"
        :inputmode="f.inputmode"
        :autocomplete="f.autocomplete"
        :aria-invalid="!!errors[f.key]"
      />
      <span v-if="f.hint && !errors[f.key]" class="muted mt-1 block text-xs">{{ f.hint }}</span>
      <span v-if="errors[f.key]" class="link-danger mt-1 block">{{ errors[f.key] }}</span>
    </label>
  </div>
</template>
