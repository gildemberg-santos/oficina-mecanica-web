import { defineStore } from 'pinia'
import { ref, shallowRef } from 'vue'
import { companiesApi, crudApi, productsApi, usersApi } from '@/services/endpoints'
import type { Client, Company, Product, ServiceItem, User, Vehicle } from '@/types/models'

type Api<T> = ReturnType<typeof crudApi<T>>

function defineCrudStore<T>(name: string, api: Api<T>) {
  return defineStore(name, () => {
    const items = shallowRef<T[]>([])
    const loading = ref(false)
    const error = ref('')
    let lastParams: object = {}
    let sequence = 0

    async function fetch(params: object = lastParams) {
      lastParams = params
      const current = ++sequence
      loading.value = true
      error.value = ''
      try {
        const result = await api.list(params)
        if (current === sequence) items.value = result
      } catch (e) {
        if (current === sequence) error.value = (e as Error).message
      } finally {
        if (current === sequence) loading.value = false
      }
    }
    async function save(id: string | null, body: unknown) {
      const saved = id ? await api.update(id, body) : await api.create(body)
      await fetch()
      return saved
    }
    async function remove(id: string) {
      await api.remove(id)
      await fetch()
    }
    return { items, loading, error, fetch, save, remove }
  })
}

export const useClientStore = defineCrudStore<Client>('clients', crudApi<Client>('/clients'))
export const useVehicleStore = defineCrudStore<Vehicle>('vehicles', crudApi<Vehicle>('/vehicles'))
export const useProductStore = defineCrudStore<Product>('products', productsApi)
export const useServiceStore = defineCrudStore<ServiceItem>('services', crudApi<ServiceItem>('/services'))
export const useUserStore = defineCrudStore<User>('users', usersApi)
export const useCompanyStore = defineCrudStore<Company>('companies', companiesApi)
