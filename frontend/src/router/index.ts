import { createRouter, createWebHistory } from 'vue-router'



const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue') },
    {
      path: '/',
      component: () => import('@/components/layout/AppLayout.vue'),
      meta: { auth: true },
      children: [
        { path: '', redirect: '/dashboard' },
        { path: 'dashboard', name: 'dashboard', component: () => import('@/views/dashboard/DashboardView.vue') },
        { path: 'work-orders', name: 'work-orders', component: () => import('@/views/work-orders/WorkOrderListView.vue') },
        { path: 'clients', name: 'clients', component: () => import('@/views/clients/ClientListView.vue') },
        { path: 'vehicles', name: 'vehicles', component: () => import('@/views/vehicles/VehicleListView.vue') },
        { path: 'products', name: 'products', component: () => import('@/views/products/ProductListView.vue') },
        { path: 'services', name: 'services', component: () => import('@/views/services/ServiceListView.vue') },
        { path: 'cash', name: 'cash', component: () => import('@/views/cash/CashView.vue') },
        { path: 'settings', name: 'settings', component: () => import('@/views/settings/SettingsView.vue') },
      ],
    },
    { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('@/views/NotFoundView.vue') },
  ],
})

router.beforeEach(async (to) => {
  const { useAuthStore } = await import('@/stores/auth')
  const auth = useAuthStore()
  if (!auth.ready) await auth.load()
  if (to.meta.auth && !auth.user) return { name: 'login' }
  if (to.name === 'login' && auth.user) return { name: 'dashboard' }
})

export default router
