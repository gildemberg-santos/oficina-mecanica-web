<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import AppIcon from '@/components/AppIcon.vue'
import HelpPopover from '@/components/HelpPopover.vue'
import NextCoreCredit from '@/components/NextCoreCredit.vue'
import PublicHelpBar from '@/components/PublicHelpBar.vue'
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
    await router.push(auth.home)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="brand-backdrop flex min-h-screen flex-col">
    <PublicHelpBar />
    <div class="flex flex-1 flex-col items-center justify-center gap-4 p-4">
      <form class="card w-full max-w-sm space-y-4 !p-6 shadow-lg sm:!p-8" @submit.prevent="submit">
        <div class="flex flex-col items-center gap-3 pb-2 text-center">
          <span class="flex h-12 w-12 items-center justify-center rounded-xl bg-brand-600 text-white">
            <AppIcon name="wrench" class="!h-7 !w-7" />
          </span>
          <h1 class="text-xl font-bold">Oficina Mecânica</h1>
          <p class="muted text-sm">Entre com seu e-mail e senha</p>
        </div>
        <div class="with-help">
          <label class="block text-sm font-medium"
            >E-mail<input v-model="email" type="email" class="input" autocomplete="username" required
          /></label>
          <HelpPopover topic="login.email" />
        </div>
        <div class="with-help">
          <label class="block text-sm font-medium"
            >Senha<input v-model="password" type="password" class="input" autocomplete="current-password" required
          /></label>
          <HelpPopover topic="login.password" />
        </div>
        <p v-if="error" class="link-danger" role="alert">{{ error }}</p>
        <button class="btn btn-primary w-full" :disabled="loading">{{ loading ? 'Entrando...' : 'Entrar' }}</button>
      </form>
      <NextCoreCredit />
    </div>
  </div>
</template>
