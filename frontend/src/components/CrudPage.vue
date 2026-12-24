<script setup lang="ts" generic="T extends { id: string }">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import type { ZodType, ZodTypeDef } from 'zod'
import { useAction } from '@/composables/useAction'
import { firstPage } from '@/stores/pagedList'
import { useUiStore } from '@/stores/useUiStore'
import DataState from './DataState.vue'
import FormModal from './FormModal.vue'
import PaginationNav from './PaginationNav.vue'
import type { Field } from './fields'

const props = defineProps<{
  title: string
  singular: string
  store: {
    items: T[]
    meta: { total: number }
    page: number
    goTo: (page: number) => Promise<void>
    loading: boolean
    error: string
    fetch: (params?: object) => Promise<void>
    save: (id: string | null, body: unknown) => Promise<unknown>
    remove: (id: string) => Promise<void>
  }
  columns: { label: string; value: (item: T) => string; highlight?: (item: T) => boolean }[]
  fields: Field[]
  schema: ZodType<unknown, ZodTypeDef, unknown>
  toForm: (item?: T) => Record<string, unknown>
  /** Filtro booleano opcional, também aceito na URL (?lowStock=true). */
  toggle?: { param: string; label: string }
  /** Filtro de escolha opcional; vazio mostra todos. */
  choice?: { param: string; label: string; options: { value: string; label: string }[] }
}>()

const route = useRoute()
const ui = useUiStore()
const { run } = useAction()
const filters = reactive({
  q: '',
  choice: '',
  toggled: !!props.toggle && route.query[props.toggle.param] === 'true',
})
const editing = ref<{ id: string | null; initial: Record<string, unknown> } | null>(null)

function load() {
  return props.store.fetch(
    firstPage({
      q: filters.q,
      ...(props.toggle ? { [props.toggle.param]: filters.toggled } : {}),
      ...(props.choice ? { [props.choice.param]: filters.choice } : {}),
    }),
  )
}
let timer: ReturnType<typeof setTimeout>
watch(
  () => filters.q,
  () => {
    clearTimeout(timer)
    timer = setTimeout(load, 300)
  },
)
watch(() => [filters.toggled, filters.choice], load)
onMounted(load)

async function remove(item: T) {
  if (await ui.confirm({ title: `Excluir ${props.singular}`, message: 'Esta ação não pode ser desfeita.' }))
    await run(() => props.store.remove(item.id), 'Excluído')
}
</script>

<template>
  <div>
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <h2 class="text-2xl font-bold">{{ title }}</h2>
      <button type="button" class="btn btn-primary" @click="editing = { id: null, initial: toForm() }">
        Adicionar {{ singular }}
      </button>
    </div>
    <div class="mb-3 flex flex-wrap items-center gap-3">
      <input v-model="filters.q" class="input max-w-sm" placeholder="Buscar..." aria-label="Buscar" />
      <select v-if="choice" v-model="filters.choice" class="input max-w-52" :aria-label="choice.label">
        <option value="">{{ choice.label }}: todos</option>
        <option v-for="o in choice.options" :key="o.value" :value="o.value">{{ o.label }}</option>
      </select>
      <label v-if="toggle" class="flex items-center gap-2 text-sm">
        <input v-model="filters.toggled" type="checkbox" /> {{ toggle.label }}
      </label>
    </div>
    <DataState
      :loading="store.loading"
      :error="store.error"
      :empty="store.items.length === 0"
      emptyText="Nenhum registro encontrado."
    >
      <div class="card overflow-x-auto !p-0">
        <table class="table">
          <thead>
            <tr>
              <th v-for="c in columns" :key="c.label">{{ c.label }}</th>
              <th>Ações</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in store.items" :key="item.id">
              <td
                v-for="c in columns"
                :key="c.label"
                :style="c.highlight?.(item) ? { color: 'var(--color-warning)', fontWeight: 600 } : {}"
              >
                {{ c.value(item) }}
              </td>
              <td class="space-x-3 whitespace-nowrap">
                <button type="button" class="link" @click="editing = { id: item.id, initial: toForm(item) }">
                  Editar
                </button>
                <slot name="actions" :item="item" />
                <button type="button" class="link-danger" @click="remove(item)">Excluir</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </DataState>
    <PaginationNav :page="store.page" :total="store.meta.total" :loading="store.loading" @go="store.goTo" />
    <FormModal
      v-if="editing"
      :title="`${editing.id ? 'Editar' : 'Adicionar'} ${singular}`"
      :fields="editing.id ? fields.filter((f) => !f.createOnly) : fields"
      :schema="schema"
      :initial="editing.initial"
      :submit="(v) => store.save(editing!.id, v)"
      @close="editing = null"
    />
  </div>
</template>
