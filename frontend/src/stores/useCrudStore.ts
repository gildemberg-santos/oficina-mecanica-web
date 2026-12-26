import { defineStore } from 'pinia'
import { companiesApi, crudApi, productGroupsApi, productsApi, usersApi } from '@/services/endpoints'
import type { Client, CompanyOverview, Product, ProductGroup, ServiceItem, User, Vehicle } from '@/types/models'
import { pagedList } from './pagedList'

type Api<T> = ReturnType<typeof crudApi<T>>

function defineCrudStore<T>(name: string, api: Api<T>) {
  return defineStore(name, () => {
    const list = pagedList(api.list)
    async function save(id: string | null, body: unknown) {
      const saved = id ? await api.update(id, body) : await api.create(body)
      await list.fetch()
      return saved
    }
    async function remove(id: string) {
      await api.remove(id)
      await list.fetch()
    }
    return { ...list, save, remove }
  })
}

export const useClientStore = defineCrudStore<Client>('clients', crudApi<Client>('/clients'))
export const useVehicleStore = defineCrudStore<Vehicle>('vehicles', crudApi<Vehicle>('/vehicles'))
export const useProductStore = defineCrudStore<Product>('products', productsApi)
export const useProductGroupStore = defineCrudStore<ProductGroup>('productGroups', productGroupsApi)
/** Todos os grupos, sem paginação, para as opções dos formulários. */
export const useAllProductGroupsStore = defineCrudStore<ProductGroup>('allProductGroups', productGroupsApi)
export const useServiceStore = defineCrudStore<ServiceItem>('services', crudApi<ServiceItem>('/services'))
export const useUserStore = defineCrudStore<User>('users', usersApi)
export const useCompanyStore = defineCrudStore<CompanyOverview>('companies', companiesApi)
