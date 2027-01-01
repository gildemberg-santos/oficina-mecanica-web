<script setup lang="ts">
import HelpPopover from '@/components/HelpPopover.vue'
import { onMounted, ref } from 'vue'
import CompanyLogo from '@/components/CompanyLogo.vue'
import FormModal from '@/components/FormModal.vue'
import type { Field } from '@/components/fields'
import { useAction } from '@/composables/useAction'
import { cardFeesSchema, changePasswordSchema, userSchema } from '@/features/schemas'
import { useAuthStore } from '@/stores/auth'
import { useUserStore } from '@/stores/useCrudStore'
import { useDashboardStore } from '@/stores/useDashboardStore'
import { useUiStore } from '@/stores/useUiStore'
import type { CardFees, PasswordChange, User } from '@/types/models'
import { centsToInput, formatDate } from '@/utils/format'

const auth = useAuthStore()
const ui = useUiStore()
const users = useUserStore()
const dashboard = useDashboardStore()
const { run } = useAction()
const editing = ref<{ user: User | null } | null>(null)

const changingPassword = ref(false)
const passwordFields: Field[] = [
  {
    key: 'currentPassword',
    label: 'Senha atual',
    type: 'password',
    autocomplete: 'current-password',
    required: true,
    wide: true,
  },
  { key: 'newPassword', label: 'Nova senha', type: 'password', autocomplete: 'new-password', required: true },
  {
    key: 'confirmation',
    label: 'Repita a nova senha',
    type: 'password',
    autocomplete: 'new-password',
    required: true,
  },
]

const editingFees = ref(false)
const feeFields: Field[] = [
  { key: 'creditBps', label: 'Crédito (%)', inputmode: 'decimal' },
  { key: 'debitBps', label: 'Débito (%)', inputmode: 'decimal' },
]
const feesText = () => {
  const fees = auth.user!.company!.cardFees
  return { creditBps: centsToInput(fees.creditBps), debitBps: centsToInput(fees.debitBps) }
}

const roles = [
  { value: 'operator', label: 'Operador' },
  { value: 'owner', label: 'Owner' },
]
const fields = (user: User | null): Field[] => [
  { key: 'name', label: 'Nome', required: true },
  ...(user ? [] : [{ key: 'email', label: 'E-mail', type: 'email' as const, required: true }]),
  { key: 'password', label: user ? 'Nova senha (opcional)' : 'Senha', type: 'password', required: !user },
  { key: 'role', label: 'Perfil', type: 'select', options: roles },
  ...(user ? [{ key: 'active', label: 'Ativo', type: 'checkbox' as const }] : []),
]
const initial = (user: User | null) => ({
  name: user?.name ?? '',
  email: user?.email ?? '',
  password: '',
  role: user?.role ?? 'operator',
  active: user?.active ?? true,
})
async function save(value: unknown) {
  const user = editing.value!.user
  const { email, ...rest } = value as ReturnType<typeof initial>
  await users.save(user?.id ?? null, user ? rest : { ...rest, email })
}

onMounted(() => {
  if (!auth.isOwner) return
  void users.fetch({})
  void run(dashboard.loadAudit)
})
</script>

<template>
  <div class="max-w-4xl space-y-4">
    <h2 class="page-title">Configurações</h2>
    <div class="card text-sm">
      <div class="flex justify-end">
        <HelpPopover topic="settings.account" label="Sua conta" />
      </div>
      <p>
        <strong>{{ auth.user?.name }}</strong> ({{ auth.user?.email }})
      </p>
      <p v-if="auth.user?.company" class="muted">{{ auth.user.company.name }}</p>
      <label class="mt-2 flex min-h-11 items-center gap-2 md:min-h-8">
        <input type="checkbox" :checked="ui.dark" @change="ui.setDark(!ui.dark)" /> Modo escuro
      </label>
      <button v-if="!auth.isImpersonating" type="button" class="btn mt-3" @click="changingPassword = true">
        Alterar minha senha
      </button>
    </div>

    <template v-if="auth.isOwner">
      <CompanyLogo v-if="auth.user?.company" />
      <div v-if="auth.user?.company" class="card flex flex-wrap items-center justify-between gap-3 text-sm">
        <div>
          <div class="flex items-center gap-1">
            <h3 class="font-semibold">Taxas de cartão</h3>
            <HelpPopover topic="settings.fees" />
          </div>
          <p>Crédito: {{ feesText().creditBps }}% · Débito: {{ feesText().debitBps }}%</p>
          <p class="muted">Lançadas como saída no caixa a cada recebimento de OS no cartão.</p>
        </div>
        <button type="button" class="btn" @click="editingFees = true">Alterar taxas</button>
      </div>
      <div class="card !p-0">
        <div class="flex flex-wrap gap-3 p-4 items-center justify-between">
          <div class="flex items-center gap-1">
            <h3 class="font-semibold">Usuários</h3>
            <HelpPopover topic="settings.users" />
          </div>
          <button type="button" class="btn btn-primary" @click="editing = { user: null }">Adicionar usuário</button>
        </div>
        <p v-if="users.error" class="link-danger px-4 pb-4">{{ users.error }}</p>
        <div class="overflow-x-auto">
          <table class="table">
            <thead>
              <tr>
                <th>Nome</th>
                <th>E-mail</th>
                <th>Perfil</th>
                <th>Situação</th>
                <th>Ações</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="u in users.items" :key="u.id">
                <td class="cell-title">{{ u.name }}</td>
                <td data-label="E-mail">{{ u.email }}</td>
                <td data-label="Perfil">{{ u.role }}</td>
                <td data-label="Situação">
                  <span class="badge" :style="{ '--tone': u.active ? 'var(--color-success)' : 'var(--color-muted)' }">{{
                    u.active ? 'Ativo' : 'Inativo'
                  }}</span>
                </td>
                <td class="cell-actions">
                  <button type="button" class="link" @click="editing = { user: u }">Editar</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="flex justify-end">
        <HelpPopover topic="settings.audit" label="Sobre a auditoria" />
      </div>
      <details class="card !p-0">
        <summary class="cursor-pointer p-4 font-semibold">Auditoria (últimos registros)</summary>
        <div class="max-h-96 overflow-auto">
          <table class="table">
            <thead>
              <tr>
                <th>Quando</th>
                <th>Quem</th>
                <th>O quê</th>
                <th>Ação</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="a in dashboard.audit" :key="a.id">
                <td data-label="Quando">{{ formatDate(a.createdAt) }}</td>
                <td data-label="Quem">
                  {{
                    a.byAdmin
                      ? 'Administrador da plataforma'
                      : (users.items.find((u) => u.id === a.actorId)?.name ?? '-')
                  }}
                </td>
                <td data-label="O quê">{{ a.entity }}</td>
                <td data-label="Ação">{{ a.action }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </details>
    </template>

    <FormModal
      v-if="changingPassword"
      title="Alterar minha senha"
      :fields="passwordFields"
      :schema="changePasswordSchema"
      help="settings.password"
      :initial="{ currentPassword: '', newPassword: '', confirmation: '' }"
      :submit="(v) => auth.changePassword(v as PasswordChange)"
      @close="changingPassword = false"
    />
    <FormModal
      v-if="editingFees"
      title="Taxas de cartão"
      :fields="feeFields"
      :schema="cardFeesSchema"
      help="settings.fees"
      :initial="feesText()"
      :submit="(v) => auth.setCardFees(v as CardFees)"
      @close="editingFees = false"
    />
    <FormModal
      v-if="editing"
      :title="editing.user ? 'Editar usuário' : 'Adicionar usuário'"
      :fields="fields(editing.user)"
      :schema="
        editing.user
          ? userSchema.omit({ email: true })
          : userSchema.refine((v) => v.password, { message: 'Informe a senha', path: ['password'] })
      "
      :initial="initial(editing.user)"
      help="settings.user.form"
      :submit="save"
      @close="editing = null"
    />
  </div>
</template>
