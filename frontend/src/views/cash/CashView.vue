<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { cashApi } from '@/services/modules'
import type { CashRegister, CashMovement } from '@/types/models'

const current = ref<CashRegister | null>(null)
const movements = ref<CashMovement[]>([])
const summary = ref<any>(null)
const loading = ref(true)
const error = ref('')
const opening = ref(0)
const mv = ref({ type: 'entrada', category: '', description: '', amountCents: 0, paymentMethod: 'dinheiro' })

function money(cents: number) { return new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format((cents||0)/100) }
async function load() {
  loading.value = true; error.value = ''
  try { const r = await cashApi.current(); current.value = r.data; movements.value = r.movements || []; summary.value = r.summary || null }
  catch (e:any) { error.value = e?.error?.message || 'Erro ao carregar caixa' }
  finally { loading.value = false }
}
async function openCash() {
  try { await cashApi.open(Math.round(opening.value * 100)); opening.value = 0; await load() } catch(e:any){ error.value = e?.error?.message || 'Erro ao abrir caixa' }
}
async function closeCash() {
  if (!current.value || !confirm('Fechar caixa?')) return
  try { await cashApi.close(current.value.id); await load() } catch(e:any){ error.value = e?.error?.message || 'Erro ao fechar caixa' }
}
async function addMovement() {
  if (!current.value) return
  try {
    await cashApi.addMovement(current.value.id, { ...mv.value, amountCents: Math.round(mv.value.amountCents * 100) })
    mv.value = { type: 'entrada', category: '', description: '', amountCents: 0, paymentMethod: 'dinheiro' }
    await load()
  } catch(e:any){ error.value = e?.error?.message || 'Erro ao lançar movimento' }
}
async function removeMovement(id: string) {
  if (!confirm('Excluir movimento?')) return
  try { await cashApi.removeMovement(id); await load() } catch(e:any){ error.value = e?.error?.message || 'Erro ao excluir movimento' }
}
onMounted(load)
</script>
<template>
  <div>
    <h2 class="text-2xl font-bold mb-2">Caixa</h2>
    <p v-if="error" class="text-red-600 mb-3">{{ error }}</p>
    <p v-if="loading" class="text-slate-500">Carregando...</p>
    <template v-else>
      <div v-if="!current" class="bg-white border rounded-lg p-4 mb-4 max-w-md">
        <h3 class="font-semibold mb-3">Abrir caixa</h3>
        <label class="block text-sm mb-1">Saldo inicial (R$)</label>
        <input v-model.number="opening" type="number" step="0.01" min="0" class="border rounded px-3 py-2 w-full mb-3" />
        <button class="bg-brand-600 text-white rounded px-4 py-2" @click="openCash">Abrir caixa</button>
      </div>

      <div v-else class="space-y-4">
        <div class="bg-white border rounded-lg p-4">
          <div class="flex flex-wrap items-center justify-between gap-4">
            <div>
              <div class="text-sm text-slate-500">Caixa aberto</div>
              <div class="font-semibold">Saldo inicial: {{ money(current.openingBalanceCents) }}</div>
              <div class="text-sm">Entradas: {{ money(summary?.entriesCents||0) }} | Saídas: {{ money(summary?.exitsCents||0) }}</div>
              <div class="text-lg font-bold">Saldo atual: {{ money(summary?.balanceCents||0) }}</div>
            </div>
            <button class="border border-red-300 text-red-700 rounded px-4 py-2" @click="closeCash">Fechar caixa</button>
          </div>
        </div>

        <form class="bg-white border rounded-lg p-4 grid gap-3 md:grid-cols-5" @submit.prevent="addMovement">
          <select v-model="mv.type" class="border rounded px-3 py-2"><option value="entrada">Entrada</option><option value="saida">Saída</option></select>
          <input v-model="mv.category" placeholder="Categoria" class="border rounded px-3 py-2" />
          <input v-model="mv.description" placeholder="Descrição *" class="border rounded px-3 py-2" required />
          <input v-model.number="mv.amountCents" type="number" step="0.01" min="0.01" placeholder="Valor (R$)" class="border rounded px-3 py-2" required />
          <div class="flex gap-2">
            <select v-model="mv.paymentMethod" class="border rounded px-3 py-2 flex-1">
              <option value="dinheiro">Dinheiro</option><option value="pix">Pix</option><option value="credito">Crédito</option><option value="debito">Débito</option><option value="boleto">Boleto</option>
            </select>
            <button class="bg-brand-600 text-white rounded px-4 py-2">Lançar</button>
          </div>
        </form>

        <div class="bg-white border rounded-lg overflow-x-auto">
          <table class="min-w-full text-sm">
            <thead class="bg-slate-50 text-left"><tr><th class="p-3">Tipo</th><th class="p-3">Descrição</th><th class="p-3">Categoria</th><th class="p-3">Pagamento</th><th class="p-3">Valor</th><th class="p-3">Ações</th></tr></thead>
            <tbody>
              <tr v-if="movements.length===0"><td class="p-3 text-slate-500" colspan="6">Nenhum movimento.</td></tr>
              <tr v-for="m in movements" :key="m.id" class="border-t">
                <td class="p-3" :class="m.type==='entrada' ? 'text-green-700':'text-red-700'">{{ m.type }}</td>
                <td class="p-3">{{ m.description }}</td><td class="p-3">{{ m.category || '-' }}</td><td class="p-3">{{ m.paymentMethod }}</td><td class="p-3 font-medium">{{ money(m.amountCents) }}</td>
                <td class="p-3"><button class="text-red-600 hover:underline" @click="removeMovement(m.id)">Excluir</button></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>
