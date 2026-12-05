<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { workOrdersApi, clientsApi } from '@/services/modules'
import type { WorkOrder, Client } from '@/types/models'

const items = ref<WorkOrder[]>([])
const clients = ref<Client[]>([])
const loading = ref(true)
const error = ref('')
const status = ref('')
const showForm = ref(false)
const form = ref<any>({ clientId:'', type:'servico', notes:'', mileage:0, items:[] })
const newItem = ref<any>({ type:'servico', refId:'', description:'', quantity:1, unitPriceCents:0 })

function money(cents: number) { return new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format((cents||0)/100) }
const statusLabel: Record<string,string> = { aberto:'Aberto', em_andamento:'Em andamento', aguardando_peca:'Aguard. peça', pronto:'Pronto', entregue:'Entregue', cancelado:'Cancelado' }

async function load() {
  loading.value = true; error.value = ''
  try { items.value = (await workOrdersApi.list(status.value)).data } catch(e:any){ error.value = e?.error?.message || 'Erro ao carregar OS' }
  finally { loading.value = false }
}
async function loadClients() { try { clients.value = (await clientsApi.list()).data } catch {} }
function addItem() {
  if (!newItem.value.description) return
  form.value.items.push({ ...newItem.value, unitPriceCents: Math.round(Number(newItem.value.unitPriceCents) * 100) })
  newItem.value = { type:'servico', refId:'', description:'', quantity:1, unitPriceCents:0 }
}
async function create() {
  error.value = ''
  try {
    await workOrdersApi.create(form.value)
    form.value = { clientId:'', type:'servico', notes:'', mileage:0, items:[] }
    showForm.value = false
    await load()
  } catch(e:any){ error.value = e?.error?.message || 'Erro ao criar OS' }
}
async function changeStatus(id: string, st: string) {
  error.value = ''
  try { await workOrdersApi.changeStatus(id, st); await load() } catch(e:any){ error.value = e?.error?.message || 'Erro ao mudar status' }
}
onMounted(async () => { await Promise.all([load(), loadClients()]) })
</script>
<template>
  <div>
    <div class="flex items-center justify-between mb-4 gap-4">
      <div><h2 class="text-2xl font-bold">Ordens de Serviço</h2><p class="text-sm text-slate-600">Criação, acompanhamento e entrega de OS.</p></div>
      <button class="bg-brand-600 text-white rounded px-4 py-2" @click="showForm=!showForm">{{ showForm ? 'Fechar' : 'Nova OS' }}</button>
    </div>

    <form v-if="showForm" class="bg-white border rounded-lg p-4 mb-4 space-y-3" @submit.prevent="create">
      <div class="grid gap-3 md:grid-cols-3">
        <select v-model="form.clientId" class="border rounded px-3 py-2" required>
          <option value="">Selecione o cliente *</option>
          <option v-for="c in clients" :key="c.id" :value="c.id">{{ c.name }}</option>
        </select>
        <select v-model="form.type" class="border rounded px-3 py-2"><option value="servico">Serviço</option><option value="orcamento">Orçamento</option></select>
        <input v-model.number="form.mileage" type="number" placeholder="Quilometragem" class="border rounded px-3 py-2" />
      </div>
      <textarea v-model="form.notes" placeholder="Observações" class="border rounded px-3 py-2 w-full"></textarea>
      <div class="border rounded p-3">
        <div class="font-medium mb-2">Itens</div>
        <div class="grid gap-2 md:grid-cols-5 mb-2">
          <select v-model="newItem.type" class="border rounded px-3 py-2"><option value="servico">Serviço</option><option value="product">Produto</option></select>
          <input v-model="newItem.description" placeholder="Descrição" class="border rounded px-3 py-2 md:col-span-2" />
          <input v-model.number="newItem.quantity" type="number" step="0.01" min="0.01" placeholder="Qtd" class="border rounded px-3 py-2" />
          <div class="flex gap-2"><input v-model.number="newItem.unitPriceCents" type="number" step="0.01" min="0" placeholder="Valor (R$)" class="border rounded px-3 py-2 w-full" /><button type="button" class="border rounded px-3" @click="addItem">+</button></div>
        </div>
        <div v-for="(it,idx) in form.items" :key="idx" class="text-sm flex justify-between py-1 border-t">
          <span>{{ it.description }} ({{ it.quantity }} x {{ money(it.unitPriceCents) }})</span>
          <button type="button" class="text-red-600" @click="form.items.splice(idx,1)">remover</button>
        </div>
      </div>
      <button class="bg-brand-600 text-white rounded px-4 py-2">Criar OS</button>
    </form>

    <div class="mb-3 flex gap-2">
      <select v-model="status" class="border rounded px-3 py-2">
        <option value="">Todos os status</option>
        <option v-for="(label, val) in statusLabel" :key="val" :value="val">{{ label }}</option>
      </select>
      <button class="border rounded px-3 py-2" @click="load">Filtrar</button>
    </div>

    <p v-if="error" class="text-red-600 mb-3">{{ error }}</p>
    <div class="bg-white border rounded-lg overflow-x-auto">
      <table class="min-w-full text-sm">
        <thead class="bg-slate-50 text-left"><tr><th class="p-3">#</th><th class="p-3">Status</th><th class="p-3">Tipo</th><th class="p-3">Total</th><th class="p-3">Ações</th></tr></thead>
        <tbody>
          <tr v-if="loading"><td class="p-3" colspan="5">Carregando...</td></tr>
          <tr v-else-if="items.length===0"><td class="p-3 text-slate-500" colspan="5">Nenhuma OS.</td></tr>
          <tr v-for="o in items" :key="o.id" class="border-t">
            <td class="p-3 font-medium">#{{ o.number || o.id.slice(-6) }}</td>
            <td class="p-3">{{ statusLabel[o.status] || o.status }}</td>
            <td class="p-3">{{ o.type }}</td>
            <td class="p-3">{{ money(o.totalCents) }}</td>
            <td class="p-3 flex flex-wrap gap-2">
              <button v-if="o.status==='aberto'" class="text-blue-700 hover:underline" @click="changeStatus(o.id,'em_andamento')">Iniciar</button>
              <button v-if="o.status==='em_andamento'" class="text-amber-700 hover:underline" @click="changeStatus(o.id,'pronto')">Pronto</button>
              <button v-if="o.status==='pronto' || o.status==='em_andamento'" class="text-green-700 hover:underline" @click="changeStatus(o.id,'entregue')">Entregar</button>
              <button v-if="o.status!=='entregue' && o.status!=='cancelado'" class="text-red-700 hover:underline" @click="changeStatus(o.id,'cancelado')">Cancelar</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <p class="text-xs text-slate-500 mt-3">Regra: ao entregar, o backend lança entrada no caixa aberto e baixa estoque dos itens produto (transacional por regra de negócio).</p>
  </div>
</template>
