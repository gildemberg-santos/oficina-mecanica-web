import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { TopicKey } from '@/help/topics'

export interface Confirmation {
  title: string
  message: string
  /** Quando definido, o usuário precisa digitar este texto para confirmar. */
  phrase?: string
  help?: TopicKey
}

export const useUiStore = defineStore('ui', () => {
  const dark = ref(false)
  const toasts = ref<{ id: number; message: string; error: boolean }[]>([])
  const pending = ref<(Confirmation & { resolve: (ok: boolean) => void }) | null>(null)
  let nextId = 0

  function setDark(value: boolean) {
    dark.value = value
    document.documentElement.classList.toggle('dark', value)
    localStorage.setItem('om_dark', String(value))
  }
  const initTheme = () => setDark(localStorage.getItem('om_dark') === 'true')

  function notify(message: string, error = false) {
    const id = ++nextId
    toasts.value.push({ id, message, error })
    setTimeout(() => (toasts.value = toasts.value.filter((t) => t.id !== id)), 5000)
  }

  function confirm(options: Confirmation): Promise<boolean> {
    return new Promise((resolve) => (pending.value = { ...options, resolve }))
  }
  function answer(ok: boolean) {
    pending.value?.resolve(ok)
    pending.value = null
  }
  return { dark, toasts, pending, setDark, initTheme, notify, confirm, answer }
})
