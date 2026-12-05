<script setup lang="ts">
import { useAuthStore } from '@/stores/auth'
import { useRouter } from 'vue-router'
const auth = useAuthStore()
const router = useRouter()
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
async function logout() { await auth.logout(); router.push('/login') }
</script>

<template>
  <div class="min-h-screen bg-slate-50 text-slate-900">
    <div class="flex min-h-screen">
      <aside class="hidden w-64 border-r border-slate-200 bg-white p-4 md:block">
        <div class="mb-6">
          <h1 class="text-lg font-bold text-brand-700">Oficina Mecânica</h1>
          <p class="text-xs text-slate-500">Gestão web</p>
        </div>
        <nav class="space-y-1">
          <RouterLink v-for="link in links" :key="link.to" :to="link.to" class="block rounded px-3 py-2 text-sm hover:bg-slate-100" active-class="bg-brand-50 text-brand-700 font-medium">
            {{ link.label }}
          </RouterLink>
        </nav>
        <div class="mt-8 border-t pt-4 text-sm">
          <div class="font-medium">{{ auth.user?.name }}</div>
          <div class="text-slate-500 text-xs mb-2">{{ auth.user?.role }}</div>
          <button class="text-red-600 hover:underline" @click="logout">Sair</button>
        </div>
      </aside>
      <main class="flex-1">
        <header class="border-b border-slate-200 bg-white px-4 py-3 md:px-6">
          <div class="flex items-center justify-between gap-4">
            <span class="font-semibold text-slate-700 md:hidden">Oficina Mecânica</span>
            <span class="text-sm text-slate-500">MVP em migração</span>
            <button class="md:hidden text-sm text-red-600" @click="logout">Sair</button>
          </div>
        </header>
        <div class="p-4 md:p-6">
          <slot />
        </div>
      </main>
    </div>
  </div>
</template>
