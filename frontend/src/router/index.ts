import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import type { FeatureKey } from '@/types/models'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    // Página do cliente da oficina; o token vem depois do # e não chega ao servidor na URL.
    { path: '/orcamento', component: () => import('@/views/PublicBudgetView.vue'), meta: { public: true } },
    { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue') },
    {
      path: '/',
      component: () => import('@/components/AppShell.vue'),
      meta: { auth: true },
      children: [
        { path: '', redirect: () => useAuthStore().home },
        { path: 'companies', component: () => import('@/views/CompaniesView.vue'), meta: { admin: true } },
        { path: 'dashboard', component: () => import('@/views/DashboardView.vue') },
        { path: 'work-orders', component: () => import('@/views/WorkOrderListView.vue') },
        { path: 'work-orders/new', component: () => import('@/views/WorkOrderFormView.vue') },
        { path: 'work-orders/:id', component: () => import('@/views/WorkOrderDetailView.vue') },
        { path: 'work-orders/:id/edit', component: () => import('@/views/WorkOrderFormView.vue') },
        { path: 'clients', component: () => import('@/views/ClientsView.vue') },
        { path: 'vehicles', component: () => import('@/views/VehiclesView.vue') },
        { path: 'products', component: () => import('@/views/ProductsView.vue') },
        { path: 'product-groups', component: () => import('@/views/ProductGroupsView.vue') },
        { path: 'services', component: () => import('@/views/ServicesView.vue') },
        { path: 'cash', component: () => import('@/views/CashView.vue') },
        { path: 'receivables', component: () => import('@/views/ReceivablesView.vue') },
        { path: 'settings', component: () => import('@/views/SettingsView.vue'), meta: { any: true } },
      ],
    },
    { path: '/:pathMatch(.*)*', component: () => import('@/views/NotFoundView.vue') },
  ],
})

router.beforeEach(async (to) => {
  if (to.meta.public) return true
  const auth = useAuthStore()
  if (!auth.ready) await auth.load()
  if (to.meta.auth && !auth.user) return '/login'
  if (to.name === 'login' && auth.user) return auth.home
  // O administrador da plataforma só vê empresas; os demais, só a própria oficina.
  if (auth.user && to.meta.auth && to.path !== '/' && !to.meta.any && !!to.meta.admin !== auth.isAdmin) return auth.home
  if (to.meta.feature && !auth.hasFeature(to.meta.feature as FeatureKey)) return auth.home
  return true
})

// A página do orçamento fica sem manifesto: o atalho do cliente guarda o link dele, e não o início do painel,
// que pede login.
router.afterEach((to) => {
  const link = document.querySelector('link[rel="manifest"]')
  if (to.meta.public) link?.removeAttribute('href')
  else link?.setAttribute('href', '/manifest.webmanifest')
})

export default router
