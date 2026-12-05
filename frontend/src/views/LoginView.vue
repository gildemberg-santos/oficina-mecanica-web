<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()
const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  error.value = ''; loading.value = true
  try { await auth.login(email.value, password.value); router.push('/dashboard') }
  catch (e: any) { error.value = e?.error?.message || 'Falha no login' }
  finally { loading.value = false }
}
</script>
<template>
  <div class="min-h-screen flex items-center justify-center bg-slate-100 p-4">
    <form class="w-full max-w-sm rounded-lg bg-white p-6 shadow" @submit.prevent="submit">
      <h1 class="text-xl font-bold text-brand-700 mb-1">Oficina Mecânica</h1>
      <p class="text-sm text-slate-500 mb-4">Acesse o sistema</p>
      <label class="block text-sm mb-1">E-mail</label>
      <input v-model="email" type="email" class="w-full border rounded px-3 py-2 mb-3" required />
      <label class="block text-sm mb-1">Senha</label>
      <input v-model="password" type="password" class="w-full border rounded px-3 py-2 mb-4" required />
      <p v-if="error" class="text-sm text-red-600 mb-3">{{ error }}</p>
      <button :disabled="loading" class="w-full bg-brand-600 text-white rounded py-2 hover:bg-brand-700 disabled:opacity-50">
        {{ loading ? 'Entrando...' : 'Entrar' }}
      </button>
    </form>
  </div>
</template>
