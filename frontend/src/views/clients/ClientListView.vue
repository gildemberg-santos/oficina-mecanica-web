<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { clientsApi } from '@/services/modules'
import type { Client } from '@/types/models'

const items = ref<Client[]>([])
const loading = ref(true)
const error = ref('')
const q = ref('')
const form = ref<Partial<Client>>({ name: '', phone: '', whatsapp: '', email: '', document: '', address: '' })
const saving = ref(false)

async function load() {
  loading.value = true; error.value = ''
  try { items.value = (await clientsApi.list(q.value)).data } catch (e: any) { error.value = e?.error?.message || 'Erro ao carregar' }
  finally { loading.value = false }
}
async function create() {
  if (!form.value.name) return
  saving.value = true
  try { await clientsApi.create(form.value); form.value = { name: '', phone: '', whatsapp: '', email: '', document: '', address: '' }; await load() }
  catch (e: any) { error.value = e?.error?.message || 'Erro ao salvar' }
  finally { saving.value = false }
}
async function remove(id: string) {
  if (!confirm('Excluir cliente?')) return
  await clientsApi.remove(id); await load()
}
onMounted(load)
</script>
<template>
  <div>
    <div class="flex items-center justify-between mb-4 gap-4">
      <div>
        <h2 class="text-2xl font-bold">Clientes</h2>
        <p class="text-sm text-slate-600">Cadastro e busca de clientes.</p>
      </div>
    </div>

    <form class="bg-white border rounded-lg p-4 mb-4 grid gap-3 md:grid-cols-3" @submit.prevent="create">
      <input v-model="form.name" placeholder="Nome *" class="border rounded px-3 py-2" required />
      <input v-model="form.phone" placeholder="Telefone" class="border rounded px-3 py-2" />
      <input v-model="form.whatsapp" placeholder="WhatsApp" class="border rounded px-3 py-2" />
      <input v-model="form.document" placeholder="CPF/CNPJ" class="border rounded px-3 py-2" />
      <input v-model="form.email" placeholder="E-mail" class="border rounded px-3 py-2" />
      <input v-model="form.address" placeholder="Endereço" class="border rounded px-3 py-2" />
      <div class="md:col-span-3">
        <button :disabled="saving" class="bg-brand-600 text-white rounded px-4 py-2">{{ saving ? 'Salvando...' : 'Adicionar cliente' }}</button>
      </div>
    </form>

    <div class="mb-3 flex gap-2">
      <input v-model="q" placeholder="Buscar por nome..." class="border rounded px-3 py-2 w-full max-w-sm" @keyup.enter="load" />
      <button class="border rounded px-3 py-2" @click="load">Buscar</button>
    </div>

    <p v-if="error" class="text-red-600 mb-3">{{ error }}</p>
    <div class="bg-white border rounded-lg overflow-x-auto">
      <table class="min-w-full text-sm">
        <thead class="bg-slate-50 text-left"><tr><th class="p-3">Nome</th><th class="p-3">Telefone</th><th class="p-3">Documento</th><th class="p-3">Ações</th></tr></thead>
        <tbody>
          <tr v-if="loading"><td class="p-3" colspan="4">Carregando...</td></tr>
          <tr v-else-if="items.length===0"><td class="p-3 text-slate-500" colspan="4">Nenhum cliente.</td></tr>
          <tr v-for="c in items" :key="c.id" class="border-t">
            <td class="p-3 font-medium">{{ c.name }}</td>
            <td class="p-3">{{ c.phone || c.whatsapp || '-' }}</td>
            <td class="p-3">{{ c.document || '-' }}</td>
            <td class="p-3"><button class="text-red-600 hover:underline" @click="remove(c.id)">Excluir</button></td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
