<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { servicesApi } from '@/services/modules'
import type { ServiceItem } from '@/types/models'
const items = ref<ServiceItem[]>([]); const loading = ref(true); const error = ref('')
const form = ref<any>({ description:'', priceCents:0 })
function money(cents:number){ return new Intl.NumberFormat('pt-BR',{style:'currency',currency:'BRL'}).format((cents||0)/100) }
async function load(){ loading.value=true; try{ items.value=(await servicesApi.list()).data } catch(e:any){ error.value=e?.error?.message||'Erro' } finally{ loading.value=false } }
async function create(){ try{ await servicesApi.create({description: form.value.description, priceCents: Math.round(form.value.priceCents*100), active:true}); form.value={description:'',priceCents:0}; await load() } catch(e:any){ error.value=e?.error?.message||'Erro ao salvar' } }
async function remove(id:string){ if(!confirm('Excluir serviço?')) return; await servicesApi.remove(id); await load() }
onMounted(load)
</script>
<template>
  <div>
    <h2 class="text-2xl font-bold mb-4">Serviços</h2>
    <p v-if="error" class="text-red-600 mb-3">{{ error }}</p>
    <form class="bg-white border rounded-lg p-4 mb-4 flex gap-3 flex-wrap" @submit.prevent="create">
      <input v-model="form.description" placeholder="Descrição *" class="border rounded px-3 py-2 flex-1 min-w-48" required />
      <input v-model.number="form.priceCents" type="number" step="0.01" min="0" placeholder="Valor (R$)" class="border rounded px-3 py-2 w-40" />
      <button class="bg-brand-600 text-white rounded px-4 py-2">Adicionar</button>
    </form>
    <div class="bg-white border rounded-lg overflow-x-auto">
      <table class="min-w-full text-sm"><thead class="bg-slate-50 text-left"><tr><th class="p-3">Descrição</th><th class="p-3">Valor</th><th class="p-3">Ações</th></tr></thead>
      <tbody>
        <tr v-if="loading"><td class="p-3" colspan="3">Carregando...</td></tr>
        <tr v-else-if="items.length===0"><td class="p-3 text-slate-500" colspan="3">Nenhum serviço.</td></tr>
        <tr v-for="s in items" :key="s.id" class="border-t"><td class="p-3 font-medium">{{ s.description }}</td><td class="p-3">{{ money(s.priceCents) }}</td><td class="p-3"><button class="text-red-600 hover:underline" @click="remove(s.id)">Excluir</button></td></tr>
      </tbody></table>
    </div>
  </div>
</template>
