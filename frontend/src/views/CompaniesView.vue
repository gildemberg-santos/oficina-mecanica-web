<script setup lang="ts">
import HelpPopover from '@/components/HelpPopover.vue'
import { computed, onMounted, ref } from 'vue'
import AppIcon from '@/components/AppIcon.vue'
import DataState from '@/components/DataState.vue'
import FeatureDialog from '@/components/FeatureDialog.vue'
import PageHeader from '@/components/PageHeader.vue'
import FormModal from '@/components/FormModal.vue'
import ModalDialog from '@/components/ModalDialog.vue'
import type { Field } from '@/components/fields'
import { companySchema, newCompanySchema, resetPasswordSchema } from '@/features/schemas'
import { useAction } from '@/composables/useAction'
import { companiesApi } from '@/services/endpoints'
import { useAuthStore } from '@/stores/auth'
import { useCompanyStore } from '@/stores/useCrudStore'
import type { Company, CompanyOverview } from '@/types/models'
import { formatDate } from '@/utils/format'

const store = useCompanyStore()
const auth = useAuthStore()
const { busy, run } = useAction()
const creating = ref(false)
const editing = ref<Company | null>(null)
const resetting = ref<CompanyOverview | null>(null)
const accessing = ref<CompanyOverview | null>(null)
/** Sem empresa, as chaves gerais; com ela, as escolhas dela. */
const switching = ref<{ company?: CompanyOverview } | null>(null)
const query = ref('')
const status = ref<'all' | 'active' | 'inactive'>('all')

const plain = (text: string) =>
  text
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
const visible = computed(() => {
  const q = plain(query.value.trim())
  return store.items.filter(
    (c) =>
      (status.value === 'all' || c.active === (status.value === 'active')) &&
      (!q || [c.name, c.document, c.ownerEmail].some((v) => plain(v ?? '').includes(q))),
  )
})
const activeCount = computed(() => store.items.filter((c) => c.active).length)

/** Entra na empresa como owner; a página recarrega para começar limpa. */
async function access(c: CompanyOverview) {
  const ok = await run(() => auth.accessCompany(c.id))
  if (ok) window.location.assign('/dashboard')
}

const companyFields: Field[] = [
  { key: 'name', label: 'Nome da empresa', required: true, wide: true },
  { key: 'document', label: 'CNPJ/CPF' },
  { key: 'phone', label: 'Telefone', type: 'tel' },
  { key: 'address', label: 'Endereço', type: 'textarea', wide: true },
]
const newFields: Field[] = [
  ...companyFields,
  { key: 'ownerName', label: 'Nome do responsável', required: true, wide: true },
  { key: 'ownerEmail', label: 'E-mail de acesso', type: 'email', required: true },
  { key: 'ownerPassword', label: 'Senha inicial', type: 'password', required: true },
]
const editFields: Field[] = [...companyFields, { key: 'active', label: 'Ativa', type: 'checkbox' }]
const resetFields: Field[] = [
  { key: 'email', label: 'E-mail do owner', type: 'email', required: true },
  { key: 'password', label: 'Nova senha', type: 'password', required: true },
]
const empty = { name: '', document: '', phone: '', address: '', ownerName: '', ownerEmail: '', ownerPassword: '' }
const toForm = (c: Company) => ({
  name: c.name,
  document: c.document,
  phone: c.phone,
  address: c.address,
  active: c.active,
})

async function switched() {
  switching.value = null
  await store.fetch({})
}
onMounted(() => store.fetch({}))
</script>

<template>
  <div>
    <PageHeader title="Empresas" help="companies.page">
      <button type="button" class="btn" @click="switching = {}">Funcionalidades</button>
      <button type="button" class="btn btn-primary" @click="creating = true">
        <AppIcon name="plus" />Adicionar empresa
      </button>
    </PageHeader>
    <div v-if="store.items.length" class="mb-4 flex flex-wrap items-center gap-3">
      <div class="relative w-full sm:max-w-sm">
        <AppIcon name="search" class="muted pointer-events-none absolute left-3 top-1/2 -translate-y-1/2" />
        <input
          v-model="query"
          class="input !pl-10"
          type="search"
          placeholder="Nome, CNPJ ou e-mail"
          aria-label="Buscar empresa"
        />
      </div>
      <select v-model="status" class="input w-auto" aria-label="Situação">
        <option value="all">Todas</option>
        <option value="active">Ativas</option>
        <option value="inactive">Inativas</option>
      </select>
      <p class="muted text-sm">{{ activeCount }} ativas de {{ store.items.length }}</p>
    </div>
    <div class="mb-2 flex justify-end">
      <HelpPopover topic="companies.list" label="Colunas e botões" />
    </div>
    <DataState
      :loading="store.loading"
      :error="store.error"
      :empty="!visible.length"
      :emptyText="store.items.length ? 'Nenhuma empresa encontrada.' : 'Nenhuma empresa cadastrada.'"
    >
      <div class="card overflow-x-auto !p-0">
        <table class="table">
          <thead>
            <tr>
              <th>Nome</th>
              <th>Responsável</th>
              <th>Usuários</th>
              <th>Último acesso</th>
              <th>Situação</th>
              <th>Ações</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in visible" :key="c.id">
              <td class="cell-title">
                {{ c.name }}
                <span v-if="c.document" class="muted block text-xs font-normal">{{ c.document }}</span>
              </td>
              <td data-label="Responsável" class="whitespace-nowrap">{{ c.ownerEmail || '-' }}</td>
              <td data-label="Usuários" class="tabular-nums">{{ c.users }}</td>
              <td data-label="Último acesso">{{ formatDate(c.lastAccessAt) }}</td>
              <td data-label="Situação">
                <span class="badge" :style="{ '--tone': c.active ? 'var(--color-success)' : 'var(--color-muted)' }">{{
                  c.active ? 'Ativa' : 'Inativa'
                }}</span>
              </td>
              <td class="cell-actions">
                <button
                  v-if="c.active"
                  type="button"
                  class="link"
                  :disabled="busy"
                  :aria-label="`Acessar ${c.name}`"
                  @click="accessing = c"
                >
                  Acessar
                </button>
                <button type="button" class="link" @click="editing = c">Editar</button>
                <button
                  type="button"
                  class="link"
                  :aria-label="`Funcionalidades de ${c.name}`"
                  @click="switching = { company: c }"
                >
                  Funcionalidades
                </button>
                <button type="button" class="link" @click="resetting = c">Redefinir senha</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </DataState>
    <FormModal
      v-if="creating"
      title="Adicionar empresa"
      :fields="newFields"
      :schema="newCompanySchema"
      help="companies.new"
      :initial="empty"
      :submit="(v) => store.save(null, v)"
      @close="creating = false"
    />
    <FormModal
      v-if="editing"
      title="Editar empresa"
      :fields="editFields"
      :schema="companySchema"
      help="companies.edit"
      :initial="toForm(editing)"
      :submit="(v) => store.save(editing!.id, v)"
      @close="editing = null"
    />
    <FormModal
      v-if="resetting"
      :title="`Redefinir senha: ${resetting.name}`"
      :fields="resetFields"
      :schema="resetPasswordSchema"
      help="companies.reset"
      :initial="{ email: resetting.ownerEmail, password: '' }"
      :submit="(v) => companiesApi.resetPassword(resetting!.id, v)"
      @close="resetting = null"
    />
    <FeatureDialog v-if="switching" :company="switching.company" @saved="switched" @close="switching = null" />
    <ModalDialog
      v-if="accessing"
      :title="`Acessar ${accessing.name}`"
      help="companies.access"
      @close="accessing = null"
    >
      <p class="text-sm">
        Você vai entrar na conta da empresa com as permissões do dono, por até 2 horas. Tudo o que fizer fica registrado
        na auditoria da empresa. Para voltar, use <strong>Voltar para Empresas</strong> no topo da tela.
      </p>
      <div class="mt-4 flex flex-wrap justify-end gap-2">
        <button type="button" class="btn" @click="accessing = null">Cancelar</button>
        <button type="button" class="btn btn-primary" :disabled="busy" @click="access(accessing)">
          Acessar empresa
        </button>
      </div>
    </ModalDialog>
  </div>
</template>
