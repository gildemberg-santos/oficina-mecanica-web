import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { authApi } from '@/services/endpoints'
import type { Account, CardFees, PasswordChange } from '@/types/models'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<Account | null>(null)
  const ready = ref(false)
  const isOwner = computed(() => user.value?.role === 'owner')
  const isAdmin = computed(() => user.value?.role === 'platform_admin')
  const home = computed(() => (isAdmin.value ? '/companies' : '/dashboard'))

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
  async function setCardFees(fees: CardFees) {
    const company = await authApi.setCardFees(fees)
    if (user.value) user.value = { ...user.value, company }
  }
  const changePassword = (input: PasswordChange) => authApi.changePassword(input)
  return { changePassword, setCardFees, user, ready, isOwner, isAdmin, home, load, login, logout }
})
