<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const menuOpen = ref(false)
const links = [
  { to: '/dashboard', label: 'Dashboard' },
  { to: '/work-orders', label: 'Ordens de Serviço' },
  { to: '/clients', label: 'Clientes' },
  { to: '/vehicles', label: 'Veículos' },
  { to: '/products', label: 'Produtos' },
  { to: '/services', label: 'Serviços' },
  { to: '/cash', label: 'Caixa' },
  { to: '/settings', label: 'Configurações' },
]
watch(
  () => route.fullPath,
  () => (menuOpen.value = false),
)

async function logout() {
  await auth.logout()
  await router.push('/login')
}
</script>

<template>
  <div class="min-h-screen md:flex">
    <header
      class="no-print flex items-center justify-between border-b p-3 md:hidden"
      style="border-color: var(--color-border)"
    >
      <span class="font-bold">Oficina Mecânica</span>
      <button type="button" class="btn" :aria-expanded="menuOpen" @click="menuOpen = !menuOpen">Menu</button>
    </header>
    <aside class="card no-print !rounded-none md:block md:w-60 md:shrink-0" :class="menuOpen ? 'block' : 'hidden'">
      <h1 class="mb-4 hidden text-lg font-bold text-brand-500 md:block">Oficina Mecânica</h1>
      <nav class="space-y-1">
        <RouterLink
          v-for="link in links"
          :key="link.to"
          :to="link.to"
          class="block rounded px-3 py-2 text-sm"
          activeClass="bg-brand-600 text-white"
        >
          {{ link.label }}
        </RouterLink>
      </nav>
      <div class="mt-6 text-sm">
        <div class="font-medium">{{ auth.user?.name }}</div>
        <button type="button" class="link-danger" @click="logout">Sair</button>
      </div>
    </aside>
    <main class="min-w-0 flex-1 p-4 md:p-6">
      <RouterView :key="route.path" />
    </main>
  </div>
</template>
