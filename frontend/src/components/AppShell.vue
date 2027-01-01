<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import AppIcon from './AppIcon.vue'
import HelpPopover from './HelpPopover.vue'
import ScreenHelp from './ScreenHelp.vue'
import NextCoreCredit from './NextCoreCredit.vue'
import type { IconName } from './icons'

interface NavLink {
  to: string
  label: string
  icon: IconName
  /** Nome curto na barra inferior do celular; sem ele, o link fica só no menu. */
  tab?: string
}

const auth = useAuthStore()
const route = useRoute()
const menuOpen = ref(false)
const drawer = ref<HTMLElement>()
const menuButton = ref<HTMLElement>()
const settings: NavLink = { to: '/settings', label: 'Configurações', icon: 'settings' }
const shopGroups = computed<{ title?: string; links: NavLink[] }[]>(() => [
  {
    links: [
      { to: '/dashboard', label: 'Dashboard', icon: 'home', tab: 'Início' },
      { to: '/work-orders', label: 'Ordens de Serviço', icon: 'clipboard', tab: 'OS' },
    ],
  },
  {
    title: 'Financeiro',
    links: [
      { to: '/cash', label: 'Caixa', icon: 'cash', tab: 'Caixa' },
      ...(auth.hasFeature('receivables')
        ? [{ to: '/receivables', label: 'Contas a receber', icon: 'calendar', tab: 'A receber' } as NavLink]
        : []),
    ],
  },
  {
    title: 'Cadastros',
    links: [
      { to: '/clients', label: 'Clientes', icon: 'users' },
      { to: '/vehicles', label: 'Veículos', icon: 'car' },
      { to: '/products', label: 'Produtos', icon: 'box' },
      { to: '/product-groups', label: 'Grupos de produtos', icon: 'tags' },
      { to: '/services', label: 'Serviços', icon: 'wrench' },
    ],
  },
  { title: 'Sistema', links: [settings] },
])
const groups = computed(() =>
  auth.isAdmin
    ? [
        {
          links: [
            { to: '/companies', label: 'Empresas', icon: 'building', tab: 'Empresas' } as NavLink,
            { ...settings, tab: 'Ajustes' },
          ],
        },
      ]
    : shopGroups.value,
)
const tabs = computed(() => groups.value.flatMap((g) => g.links).filter((l) => l.tab))
const brand = computed(() => auth.user?.company?.name ?? 'Oficina Mecânica')

watch(
  () => route.fullPath,
  () => (menuOpen.value = false),
)
async function openMenu() {
  menuOpen.value = true
  await nextTick()
  drawer.value?.querySelector<HTMLElement>('a')?.focus()
}
function closeMenu() {
  if (!menuOpen.value) return
  menuOpen.value = false
  menuButton.value?.focus()
}
async function logout() {
  await auth.logout()
  window.location.assign('/login')
}
const leaving = ref(false)
/** Recarrega a página para nenhuma tela guardar dados da empresa. */
async function leaveCompany() {
  leaving.value = true
  try {
    await auth.leaveCompany()
    window.location.assign('/companies')
  } finally {
    leaving.value = false
  }
}
</script>

<template>
  <div class="min-h-screen lg:flex">
    <header
      class="no-print sticky top-0 z-20 flex h-14 items-center gap-3 border-b px-4 lg:hidden"
      style="border-color: var(--color-border); background: var(--color-surface)"
    >
      <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-brand-600 text-white">
        <AppIcon name="wrench" />
      </span>
      <span class="min-w-0 flex-1 truncate font-bold">{{ brand }}</span>
      <ScreenHelp class="screen-help-compact shrink-0" />
    </header>

    <div v-if="menuOpen" class="no-print fixed inset-0 z-30 bg-black/50 lg:hidden" @click="closeMenu" />
    <aside
      ref="drawer"
      class="no-print fixed inset-y-0 right-0 z-30 w-72 max-w-[85vw] flex-col border-l lg:sticky lg:top-0 lg:flex lg:h-screen lg:w-64 lg:shrink-0 lg:border-l-0 lg:border-r"
      :class="menuOpen ? 'flex' : 'hidden'"
      style="border-color: var(--color-border); background: var(--color-surface)"
      :role="menuOpen ? 'dialog' : undefined"
      :aria-modal="menuOpen || undefined"
      :aria-label="menuOpen ? 'Menu' : undefined"
      @keydown.esc="closeMenu"
    >
      <div class="flex items-center gap-3 p-4">
        <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-brand-600 text-white">
          <AppIcon name="wrench" />
        </span>
        <h1 class="min-w-0 flex-1 break-words font-bold leading-tight">{{ brand }}</h1>
        <HelpPopover topic="shell.menu" />
        <button
          type="button"
          class="muted -mr-2 flex h-11 w-11 items-center justify-center lg:hidden"
          aria-label="Fechar menu"
          @click="closeMenu"
        >
          <AppIcon name="close" />
        </button>
      </div>
      <nav class="min-h-0 flex-1 space-y-4 overflow-y-auto px-3 py-1" aria-label="Principal">
        <div v-for="(group, index) in groups" :key="index" class="space-y-0.5">
          <p v-if="group.title" class="muted px-3 pb-1 text-xs font-semibold">{{ group.title }}</p>
          <RouterLink
            v-for="link in group.links"
            :key="link.to"
            :to="link.to"
            class="nav-link"
            activeClass="nav-active"
            @click="menuOpen = false"
          >
            <AppIcon :name="link.icon" />
            {{ link.label }}
          </RouterLink>
        </div>
      </nav>
      <ScreenHelp class="hidden px-3 pt-2 lg:block" />
      <div
        class="flex flex-wrap items-center gap-x-2 border-t p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] text-sm"
        style="border-color: var(--color-border)"
      >
        <div class="min-w-0 flex-1 truncate px-1 font-medium">{{ auth.user?.name }}</div>
        <button type="button" class="link-danger flex min-h-11 items-center gap-1.5 px-2 lg:min-h-9" @click="logout">
          <AppIcon name="logout" />
          Sair
        </button>
        <NextCoreCredit class="w-full" />
      </div>
    </aside>

    <main
      class="min-w-0 flex-1 p-4 pb-[calc(var(--tabbar)+1.5rem)] md:p-6 md:pb-[calc(var(--tabbar)+1.5rem)] print:!p-4"
    >
      <div class="mx-auto max-w-7xl print:max-w-none">
        <div
          v-if="auth.isImpersonating"
          class="no-print card mb-4 flex flex-wrap items-center justify-between gap-3 text-sm"
          style="border-color: var(--color-warning)"
          role="status"
        >
          <p class="min-w-0 flex-1">
            <AppIcon name="building" class="mr-1 inline" :style="{ color: 'var(--text-warning)' }" />
            Você está na conta de <strong>{{ auth.user?.company?.name }}</strong> como administrador. O que fizer aqui
            fica registrado na auditoria da empresa.
          </p>
          <button type="button" class="btn" :disabled="leaving" @click="leaveCompany">Voltar para Empresas</button>
          <HelpPopover topic="shell.impersonation" />
        </div>
        <RouterView :key="route.path" />
      </div>
    </main>

    <nav
      class="no-print fixed inset-x-0 bottom-0 z-20 flex h-[var(--tabbar)] border-t pb-[env(safe-area-inset-bottom)] lg:hidden"
      style="border-color: var(--color-border); background: var(--color-surface)"
      aria-label="Atalhos"
    >
      <RouterLink v-for="link in tabs" :key="link.to" :to="link.to" class="tab-link" activeClass="tab-active">
        <AppIcon :name="link.icon" />
        {{ link.tab }}
      </RouterLink>
      <button ref="menuButton" type="button" class="tab-link" :aria-expanded="menuOpen" @click="openMenu">
        <AppIcon name="menu" />
        Menu
      </button>
    </nav>
  </div>
</template>
