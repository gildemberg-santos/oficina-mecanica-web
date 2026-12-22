import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { authApi } from '@/services/endpoints'
import type { User } from '@/types/models'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const ready = ref(false)
  const isOwner = computed(() => user.value?.role === 'owner')

  async function load() {
    try {
      user.value = await authApi.me()
    } catch {
      user.value = null
    } finally {
      ready.value = true
    }
  }
  async function login(email: string, password: string) {
    user.value = await authApi.login(email, password)
  }
  async function logout() {
    try {
      await authApi.logout()
    } finally {
      user.value = null
    }
  }
  const clear = () => (user.value = null)
  return { user, ready, isOwner, load, login, logout, clear }
})
