import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { authApi } from '@/services/endpoints'
import type { Account, CardFees, Company, PasswordChange } from '@/types/models'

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
  const logoUrl = computed(() => {
    const id = user.value?.company?.logoId
    return id ? authApi.logoUrl(id) : ''
  })

  function setCompany(company: Company) {
    if (user.value) user.value = { ...user.value, company }
  }
  const setCardFees = async (fees: CardFees) => setCompany(await authApi.setCardFees(fees))
  const setLogo = async (png: Blob) => setCompany(await authApi.setLogo(png))
  const removeLogo = async () => setCompany(await authApi.removeLogo())
  const changePassword = (input: PasswordChange) => authApi.changePassword(input)
  return {
    changePassword,
    setCardFees,
    setLogo,
    removeLogo,
    logoUrl,
    user,
    ready,
    isOwner,
    isAdmin,
    home,
    load,
    login,
    logout,
  }
})
