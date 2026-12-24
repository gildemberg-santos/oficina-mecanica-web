import { ref, shallowRef } from 'vue'
import type { ListMeta, ListResult } from '@/types/models'

export const PAGE_SIZE = 20

/** Filtro para a primeira página de uma listagem. */
export const firstPage = (filters: object = {}) => ({ ...filters, page: 1, pageSize: PAGE_SIZE })

/** Estado de uma listagem. Sem `page` nos parâmetros, traz a lista inteira. */
export function pagedList<T>(list: (params: object) => Promise<ListResult<T>>, loading = ref(false), error = ref('')) {
  const items = shallowRef<T[]>([])
  const meta = shallowRef<ListMeta>({ total: 0 })
  const page = ref(1)
  let params: { page?: number; pageSize?: number } = {}
  let sequence = 0

  async function fetch(next: object = params) {
    params = { ...next }
    const current = ++sequence
    loading.value = true
    error.value = ''
    try {
      let result = await list(params)
      // A página deixou de existir, por exemplo ao excluir o último item dela.
      const last = Math.max(1, Math.ceil(result.meta.total / (params.pageSize ?? PAGE_SIZE)))
      if (current === sequence && (params.page ?? 1) > last) {
        params = { ...params, page: last }
        result = await list(params)
      }
      if (current !== sequence) return
      items.value = result.items
      meta.value = result.meta
      page.value = params.page ?? 1
    } catch (e) {
      if (current === sequence) error.value = (e as Error).message
    } finally {
      if (current === sequence) loading.value = false
    }
  }
  const goTo = (n: number) => fetch({ ...params, page: n })
  return { items, meta, page, loading, error, fetch, goTo }
}
