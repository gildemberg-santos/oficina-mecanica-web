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
  error.value = ''
  loading.value = true
  try {
    await auth.login(email.value, password.value)
    await router.push('/dashboard')
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center p-4">
    <form class="card w-full max-w-sm space-y-3" @submit.prevent="submit">
      <h1 class="text-xl font-bold text-brand-500">Oficina Mecânica</h1>
      <label class="block text-sm"
        >E-mail<input v-model="email" type="email" class="input mt-1" autocomplete="username" required
      /></label>
      <label class="block text-sm"
        >Senha<input v-model="password" type="password" class="input mt-1" autocomplete="current-password" required
      /></label>
      <p v-if="error" class="link-danger" role="alert">{{ error }}</p>
      <button class="btn btn-primary w-full" :disabled="loading">{{ loading ? 'Entrando...' : 'Entrar' }}</button>
    </form>
  </div>
</template>
