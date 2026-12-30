import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { authApi, companiesApi } from '@/services/endpoints'
import type { Account, CardFees, Company, PasswordChange, FeatureKey } from '@/types/models'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<Account | null>(null)
  const ready = ref(false)
  const isOwner = computed(() => user.value?.role === 'owner')
  const isAdmin = computed(() => user.value?.role === 'platform_admin')
  /** O administrador da plataforma dentro de uma empresa. */
  const isImpersonating = computed(() => !!user.value?.impersonating)
  const home = computed(() => (isAdmin.value ? '/companies' : '/dashboard'))

  /** Só `false` esconde: o servidor é quem recusa o que está desligado. */
  const hasFeature = (key: FeatureKey) => user.value?.features?.[key] !== false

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
  /** O administrador entra na empresa como owner; a sessão de administrador é trocada. */
  async function accessCompany(id: string) {
    user.value = await companiesApi.access(id)
  }
  async function leaveCompany() {
    user.value = await authApi.leaveCompany()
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
    hasFeature,
    isOwner,
    isAdmin,
    isImpersonating,
    accessCompany,
    leaveCompany,
    home,
    load,
    login,
    logout,
  }
})
