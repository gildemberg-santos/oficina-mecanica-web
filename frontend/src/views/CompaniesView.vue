<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AppIcon from '@/components/AppIcon.vue'
import DataState from '@/components/DataState.vue'
import PageHeader from '@/components/PageHeader.vue'
import FormModal from '@/components/FormModal.vue'
import type { Field } from '@/components/fields'
import { companySchema, newCompanySchema, resetPasswordSchema } from '@/features/schemas'
import { companiesApi } from '@/services/endpoints'
import { useCompanyStore } from '@/stores/useCrudStore'
import type { Company } from '@/types/models'

const store = useCompanyStore()
const creating = ref(false)
const editing = ref<Company | null>(null)
const resetting = ref<Company | null>(null)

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

onMounted(() => store.fetch({}))
</script>

<template>
  <div>
    <PageHeader title="Empresas">
      <button type="button" class="btn btn-primary" @click="creating = true">
        <AppIcon name="plus" />Adicionar empresa
      </button>
    </PageHeader>
    <DataState
      :loading="store.loading"
      :error="store.error"
      :empty="!store.items.length"
      emptyText="Nenhuma empresa cadastrada."
    >
      <div class="card overflow-x-auto !p-0">
        <table class="table">
          <thead>
            <tr>
              <th>Nome</th>
              <th>CNPJ/CPF</th>
              <th>Situação</th>
              <th>Ações</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in store.items" :key="c.id">
              <td class="cell-title">{{ c.name }}</td>
              <td data-label="CNPJ/CPF">{{ c.document || '-' }}</td>
              <td data-label="Situação">
                <span class="badge" :style="{ '--tone': c.active ? 'var(--color-success)' : 'var(--color-muted)' }">{{
                  c.active ? 'Ativa' : 'Inativa'
                }}</span>
              </td>
              <td class="cell-actions">
                <button type="button" class="link" @click="editing = c">Editar</button>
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
      :initial="empty"
      :submit="(v) => store.save(null, v)"
      @close="creating = false"
    />
    <FormModal
      v-if="editing"
      title="Editar empresa"
      :fields="editFields"
      :schema="companySchema"
      :initial="toForm(editing)"
      :submit="(v) => store.save(editing!.id, v)"
      @close="editing = null"
    />
    <FormModal
      v-if="resetting"
      :title="`Redefinir senha: ${resetting.name}`"
      :fields="resetFields"
      :schema="resetPasswordSchema"
      :initial="{ email: '', password: '' }"
      :submit="(v) => companiesApi.resetPassword(resetting!.id, v)"
      @close="resetting = null"
    />
  </div>
</template>
