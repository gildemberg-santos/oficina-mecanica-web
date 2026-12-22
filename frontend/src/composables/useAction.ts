import { ref } from 'vue'
import { useUiStore } from '@/stores/useUiStore'

/** Executa uma ação evitando cliques duplos e exibindo o erro ou o aviso de sucesso. */
export function useAction() {
  const ui = useUiStore()
  const busy = ref(false)

  async function run(fn: () => Promise<unknown>, success?: string): Promise<boolean> {
    if (busy.value) return false
    busy.value = true
    try {
      await fn()
      if (success) ui.notify(success)
      return true
    } catch (e) {
      ui.notify((e as Error).message, true)
      return false
    } finally {
      busy.value = false
    }
  }
  return { busy, run }
}
