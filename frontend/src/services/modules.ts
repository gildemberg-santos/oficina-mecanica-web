import { api } from './http'
import type { Client, Vehicle, Product, ServiceItem, WorkOrder, CashRegister, CashMovement, User } from '@/types/models'

export const authApi = {
  login: (email: string, password: string) => api<{user: User}>('/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) }),
  logout: () => api('/auth/logout', { method: 'POST' }),
  me: () => api<{user: User}>('/auth/me'),
}

export const clientsApi = {
  list: (q='') => api<{data: Client[]}>(`/clients?q=${encodeURIComponent(q)}`),
  create: (body: Partial<Client>) => api<{data: Client}>('/clients', { method: 'POST', body: JSON.stringify(body) }),
  update: (id: string, body: Partial<Client>) => api<{data: Client}>(`/clients/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  remove: (id: string) => api<void>(`/clients/${id}`, { method: 'DELETE' }),
}

export const vehiclesApi = {
  list: (params: {clientId?: string; plate?: string} = {}) => {
    const sp = new URLSearchParams(); if (params.clientId) sp.set('clientId', params.clientId); if (params.plate) sp.set('plate', params.plate)
    return api<{data: Vehicle[]}>(`/vehicles?${sp.toString()}`)
  },
  create: (body: Partial<Vehicle>) => api<{data: Vehicle}>('/vehicles', { method: 'POST', body: JSON.stringify(body) }),
  update: (id: string, body: Partial<Vehicle>) => api<{data: Vehicle}>(`/vehicles/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  remove: (id: string) => api<void>(`/vehicles/${id}`, { method: 'DELETE' }),
}

export const productsApi = {
  list: (q='') => api<{data: Product[]}>(`/products?q=${encodeURIComponent(q)}`),
  create: (body: Partial<Product>) => api<{data: Product}>('/products', { method: 'POST', body: JSON.stringify(body) }),
  update: (id: string, body: Partial<Product>) => api<{data: Product}>(`/products/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  remove: (id: string) => api<void>(`/products/${id}`, { method: 'DELETE' }),
}

export const servicesApi = {
  list: (q='') => api<{data: ServiceItem[]}>(`/services?q=${encodeURIComponent(q)}`),
  create: (body: Partial<ServiceItem>) => api<{data: ServiceItem}>('/services', { method: 'POST', body: JSON.stringify(body) }),
  update: (id: string, body: Partial<ServiceItem>) => api<{data: ServiceItem}>(`/services/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  remove: (id: string) => api<void>(`/services/${id}`, { method: 'DELETE' }),
}

export const workOrdersApi = {
  list: (status='') => api<{data: WorkOrder[]}>(`/work-orders?status=${encodeURIComponent(status)}`),
  get: (id: string) => api<{data: WorkOrder}>(`/work-orders/${id}`),
  create: (body: any) => api<{data: WorkOrder}>('/work-orders', { method: 'POST', body: JSON.stringify(body) }),
  update: (id: string, body: any) => api<{data: WorkOrder}>(`/work-orders/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  changeStatus: (id: string, status: string) => api<{data: WorkOrder}>(`/work-orders/${id}/status`, { method: 'PATCH', body: JSON.stringify({ status }) }),
  remove: (id: string) => api<void>(`/work-orders/${id}`, { method: 'DELETE' }),
}

export const cashApi = {
  current: () => api<{data: CashRegister|null; movements?: CashMovement[]; summary?: any}>('/cash-registers/current'),
  open: (openingBalanceCents: number) => api<{data: CashRegister}>('/cash-registers/open', { method: 'POST', body: JSON.stringify({ openingBalanceCents }) }),
  close: (id: string) => api('/cash-registers/' + id + '/close', { method: 'POST' }),
  list: () => api<{data: CashRegister[]}>('/cash-registers'),
  movements: (id: string) => api<{data: CashMovement[]}>(`/cash-registers/${id}/movements`),
  addMovement: (id: string, body: any) => api<{data: CashMovement}>(`/cash-registers/${id}/movements`, { method: 'POST', body: JSON.stringify(body) }),
  removeMovement: (id: string) => api<void>(`/cash-movements/${id}`, { method: 'DELETE' }),
}

export const usersApi = {
  list: () => api<{data: User[]}>('/users'),
  create: (body: any) => api<{data: User}>('/users', { method: 'POST', body: JSON.stringify(body) }),
}

export const dashboardApi = {
  summary: () => api<{data: any}>('/dashboard/summary'),
}
