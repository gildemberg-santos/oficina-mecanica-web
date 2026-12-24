import { ref, shallowRef } from 'vue'
import { catalogApi } from '@/services/endpoints'
import type { CatalogItem } from '@/types/models'

/** Busca de peças e serviços. Só o resultado do pedido mais recente vale. */
export function useItemSearch() {
  const results = shallowRef<CatalogItem[]>([])
  const loading = ref(false)
  const error = ref('')
  let sequence = 0

  /** Devolve os itens, ou null se a busca falhou ou outra a substituiu. */
  async function search(text: string): Promise<CatalogItem[] | null> {
    const current = ++sequence
    loading.value = true
    error.value = ''
    try {
      const found = await catalogApi.search(text.trim())
      if (current !== sequence) return null
      results.value = found
      return found
    } catch (e) {
      if (current === sequence) {
        results.value = []
        error.value = (e as Error).message
      }
      return null
    } finally {
      if (current === sequence) loading.value = false
    }
  }
  /** Descarta a busca em andamento e os resultados. */
  function clear() {
    sequence++
    results.value = []
    loading.value = false
    error.value = ''
  }
  return { results, loading, error, search, clear }
}
