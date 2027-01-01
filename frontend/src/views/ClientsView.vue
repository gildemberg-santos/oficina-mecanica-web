<script setup lang="ts">
import CrudPage from '@/components/CrudPage.vue'
import type { Field } from '@/components/fields'
import { clientSchema } from '@/features/schemas'
import { useClientStore } from '@/stores/useCrudStore'
import type { Client } from '@/types/models'

const store = useClientStore()
const fields: Field[] = [
  { key: 'name', label: 'Nome', required: true, wide: true },
  { key: 'document', label: 'CPF/CNPJ' },
  { key: 'email', label: 'E-mail', type: 'email' },
  { key: 'phone', label: 'Telefone', type: 'tel' },
  { key: 'whatsapp', label: 'WhatsApp', type: 'tel', help: 'clients.whatsapp' },
  { key: 'address', label: 'Endereço', type: 'textarea', wide: true },
]
const columns = [
  { label: 'Nome', value: (c: Client) => c.name, title: true },
  { label: 'Telefone', value: (c: Client) => c.phone || c.whatsapp || '-' },
  { label: 'CPF/CNPJ', value: (c: Client) => c.document || '-' },
]
const toForm = (c?: Client) => ({
  name: c?.name ?? '',
  document: c?.document ?? '',
  email: c?.email ?? '',
  phone: c?.phone ?? '',
  whatsapp: c?.whatsapp ?? '',
  address: c?.address ?? '',
})
</script>

<template>
  <CrudPage
    title="Clientes"
    singular="cliente"
    :store="store"
    :help="{ page: 'clients.page', list: 'clients.list' }"
    :columns="columns"
    :fields="fields"
    :schema="clientSchema"
    :toForm="toForm"
    :toggle="{ param: 'withWorkOrders', label: 'Com OS' }"
  />
</template>
