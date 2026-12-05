<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { usersApi } from '@/services/modules'
import { useAuthStore } from '@/stores/auth'
import type { User } from '@/types/models'

const auth = useAuthStore()
const users = ref<User[]>([])
const error = ref('')
const loading = ref(false)
const form = ref({ name:'', email:'', password:'', role:'operator' })

async function loadUsers() {
  if (auth.user?.role !== 'owner') return
  loading.value = true; error.value = ''
  try { users.value = (await usersApi.list()).data } catch(e:any){ error.value = e?.error?.message || 'Erro ao carregar usuários' }
  finally { loading.value = false }
}
async function createUser() {
  error.value = ''
  try { await usersApi.create(form.value); form.value = { name:'', email:'', password:'', role:'operator' }; await loadUsers() }
  catch(e:any){ error.value = e?.error?.message || 'Erro ao criar usuário' }
}
onMounted(loadUsers)
</script>
<template>
  <div>
    <h2 class="text-2xl font-bold mb-4">Configurações</h2>
    <div class="bg-white border rounded-lg p-4 mb-4">
      <h3 class="font-semibold mb-2">Sessão atual</h3>
      <p class="text-sm">Usuário: <strong>{{ auth.user?.name }}</strong> ({{ auth.user?.email }})</p>
      <p class="text-sm">Perfil: {{ auth.user?.role }}</p>
    </div>

    <div v-if="auth.user?.role === 'owner'" class="bg-white border rounded-lg p-4">
      <h3 class="font-semibold mb-3">Usuários</h3>
      <p v-if="error" class="text-red-600 mb-3">{{ error }}</p>
      <form class="grid gap-3 md:grid-cols-4 mb-4" @submit.prevent="createUser">
        <input v-model="form.name" placeholder="Nome" class="border rounded px-3 py-2" required />
        <input v-model="form.email" type="email" placeholder="E-mail" class="border rounded px-3 py-2" required />
        <input v-model="form.password" type="password" placeholder="Senha" class="border rounded px-3 py-2" required />
        <div class="flex gap-2">
          <select v-model="form.role" class="border rounded px-3 py-2 flex-1"><option value="operator">Operador</option><option value="owner">Owner</option></select>
          <button class="bg-brand-600 text-white rounded px-4 py-2">Criar</button>
        </div>
      </form>
      <div class="overflow-x-auto">
        <table class="min-w-full text-sm">
          <thead class="bg-slate-50 text-left"><tr><th class="p-3">Nome</th><th class="p-3">E-mail</th><th class="p-3">Perfil</th></tr></thead>
          <tbody>
            <tr v-if="loading"><td class="p-3" colspan="3">Carregando...</td></tr>
            <tr v-for="u in users" :key="u.id" class="border-t"><td class="p-3">{{ u.name }}</td><td class="p-3">{{ u.email }}</td><td class="p-3">{{ u.role }}</td></tr>
          </tbody>
        </table>
      </div>
    </div>
    <p v-else class="text-sm text-slate-500">Apenas o owner pode gerenciar usuários.</p>
  </div>
</template>
