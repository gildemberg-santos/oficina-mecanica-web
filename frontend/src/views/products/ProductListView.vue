<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { productsApi } from '@/services/modules'
import type { Product } from '@/types/models'
const items = ref<Product[]>([]); const loading = ref(true); const error = ref('')
const form = ref<any>({ code:'', description:'', stockQty:0, minStockQty:0, costCents:0, salePriceCents:0, active:true })
function money(cents:number){ return new Intl.NumberFormat('pt-BR',{style:'currency',currency:'BRL'}).format((cents||0)/100) }
async function load(){ loading.value=true; try{ items.value=(await productsApi.list()).data } catch(e:any){ error.value=e?.error?.message||'Erro' } finally{ loading.value=false } }
async function create(){ try{ const body={...form.value, costCents: Math.round(form.value.costCents*100), salePriceCents: Math.round(form.value.salePriceCents*100)}; await productsApi.create(body); form.value={code:'',description:'',stockQty:0,minStockQty:0,costCents:0,salePriceCents:0,active:true}; await load() } catch(e:any){ error.value=e?.error?.message||'Erro ao salvar' } }
async function remove(id:string){ if(!confirm('Excluir produto?')) return; await productsApi.remove(id); await load() }
onMounted(load)
</script>
<template>
  <div>
    <h2 class="text-2xl font-bold mb-4">Produtos / Estoque</h2>
    <p v-if="error" class="text-red-600 mb-3">{{ error }}</p>
    <form class="bg-white border rounded-lg p-4 mb-4 grid gap-3 md:grid-cols-4" @submit.prevent="create">
      <input v-model="form.code" placeholder="Código" class="border rounded px-3 py-2" />
      <input v-model="form.description" placeholder="Descrição *" class="border rounded px-3 py-2 md:col-span-2" required />
      <input v-model.number="form.salePriceCents" type="number" step="0.01" min="0" placeholder="Preço venda (R$)" class="border rounded px-3 py-2" />
      <input v-model.number="form.costCents" type="number" step="0.01" min="0" placeholder="Custo (R$)" class="border rounded px-3 py-2" />
      <input v-model.number="form.stockQty" type="number" step="0.01" placeholder="Estoque atual" class="border rounded px-3 py-2" />
      <input v-model.number="form.minStockQty" type="number" step="0.01" placeholder="Estoque mínimo" class="border rounded px-3 py-2" />
      <div><button class="bg-brand-600 text-white rounded px-4 py-2 w-full">Adicionar</button></div>
    </form>
    <div class="bg-white border rounded-lg overflow-x-auto">
      <table class="min-w-full text-sm"><thead class="bg-slate-50 text-left"><tr><th class="p-3">Descrição</th><th class="p-3">Estoque</th><th class="p-3">Mín.</th><th class="p-3">Venda</th><th class="p-3">Ações</th></tr></thead>
      <tbody>
        <tr v-if="loading"><td class="p-3" colspan="5">Carregando...</td></tr>
        <tr v-else-if="items.length===0"><td class="p-3 text-slate-500" colspan="5">Nenhum produto.</td></tr>
        <tr v-for="p in items" :key="p.id" class="border-t">
          <td class="p-3 font-medium">{{ p.description }} <span class="text-xs text-slate-400">{{ p.code }}</span></td>
          <td class="p-3" :class="p.minStockQty>0 && p.stockQty<=p.minStockQty ? 'text-amber-700 font-semibold' : ''">{{ p.stockQty }}</td>
          <td class="p-3">{{ p.minStockQty }}</td><td class="p-3">{{ money(p.salePriceCents) }}</td>
          <td class="p-3"><button class="text-red-600 hover:underline" @click="remove(p.id)">Excluir</button></td>
        </tr>
      </tbody></table>
    </div>
  </div>
</template>
