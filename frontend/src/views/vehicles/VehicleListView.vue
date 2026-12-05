<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { vehiclesApi, clientsApi } from '@/services/modules'
import type { Vehicle, Client } from '@/types/models'
const items = ref<Vehicle[]>([]); const clients = ref<Client[]>([]); const loading = ref(true); const error = ref('')
const form = ref<any>({ clientId:'', plate:'', model:'', brand:'', year:0, color:'', mileage:0 })
async function load(){ loading.value=true; try{ items.value=(await vehiclesApi.list()).data } catch(e:any){ error.value=e?.error?.message||'Erro' } finally{ loading.value=false } }
async function loadClients(){ try{ clients.value=(await clientsApi.list()).data } catch{} }
async function create(){ try{ await vehiclesApi.create(form.value); form.value={ clientId:'', plate:'', model:'', brand:'', year:0, color:'', mileage:0 }; await load() } catch(e:any){ error.value=e?.error?.message||'Erro ao salvar' } }
async function remove(id:string){ if(!confirm('Excluir veículo?')) return; await vehiclesApi.remove(id); await load() }
onMounted(async ()=>{ await Promise.all([load(), loadClients()]) })
</script>
<template>
  <div>
    <h2 class="text-2xl font-bold mb-4">Veículos</h2>
    <p v-if="error" class="text-red-600 mb-3">{{ error }}</p>
    <form class="bg-white border rounded-lg p-4 mb-4 grid gap-3 md:grid-cols-4" @submit.prevent="create">
      <select v-model="form.clientId" class="border rounded px-3 py-2 md:col-span-2" required>
        <option value="">Selecione o cliente *</option>
        <option v-for="c in clients" :key="c.id" :value="c.id">{{ c.name }}</option>
      </select>
      <input v-model="form.plate" placeholder="Placa" class="border rounded px-3 py-2" />
      <input v-model="form.model" placeholder="Modelo" class="border rounded px-3 py-2" />
      <input v-model="form.brand" placeholder="Marca" class="border rounded px-3 py-2" />
      <input v-model="form.color" placeholder="Cor" class="border rounded px-3 py-2" />
      <input v-model.number="form.year" type="number" placeholder="Ano" class="border rounded px-3 py-2" />
      <div><button class="bg-brand-600 text-white rounded px-4 py-2 w-full">Adicionar</button></div>
    </form>
    <div class="bg-white border rounded-lg overflow-x-auto">
      <table class="min-w-full text-sm"><thead class="bg-slate-50 text-left"><tr><th class="p-3">Placa</th><th class="p-3">Modelo</th><th class="p-3">Marca</th><th class="p-3">Ano</th><th class="p-3">Ações</th></tr></thead>
      <tbody>
        <tr v-if="loading"><td class="p-3" colspan="5">Carregando...</td></tr>
        <tr v-else-if="items.length===0"><td class="p-3 text-slate-500" colspan="5">Nenhum veículo.</td></tr>
        <tr v-for="v in items" :key="v.id" class="border-t"><td class="p-3 font-medium">{{ v.plate || '-' }}</td><td class="p-3">{{ v.model || '-' }}</td><td class="p-3">{{ v.brand || '-' }}</td><td class="p-3">{{ v.year || '-' }}</td><td class="p-3"><button class="text-red-600 hover:underline" @click="remove(v.id)">Excluir</button></td></tr>
      </tbody></table>
    </div>
  </div>
</template>
