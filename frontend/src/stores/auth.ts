import { defineStore } from 'pinia'
import { ref } from 'vue'
import { authApi } from '@/services/modules'
import type { User } from '@/types/models'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const ready = ref(false)

  async function load() {
    try { user.value = (await authApi.me()).user } catch { user.value = null } finally { ready.value = true }
  }
  async function login(email: string, password: string) {
    user.value = (await authApi.login(email, password)).user
  }
  async function logout() {
    try { await authApi.logout() } finally { user.value = null }
  }
  return { user, ready, load, login, logout }
})
