import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import { setUnauthorizedHandler } from './services/http'
import { useAuthStore } from './stores/auth'
import { useUiStore } from './stores/useUiStore'
import './styles/main.css'

const app = createApp(App).use(createPinia())
useUiStore().initTheme()

// Sessão expirada: volta ao login em vez de deixar a tela quebrada.
setUnauthorizedHandler(() => {
  const auth = useAuthStore()
  if (!auth.user) return
  auth.clear()
  void router.push('/login')
})

app.use(router).mount('#app')
