import type {
  Account,
  ApprovalInput,
  Company,
  AuditLog,
  CashDetail,
  CashRegister,
  Dashboard,
  MovementInput,
  PaymentMethod,
  Product,
  User,
  WorkOrder,
  WorkOrderInput,
  WorkOrderStatus,
} from '@/types/models'
import { api, query } from './http'

export const authApi = {
  login: (email: string, password: string) => api<Account>('/auth/login', 'POST', { email, password }),
  logout: () => api<void>('/auth/logout', 'POST'),
  me: () => api<Account>('/auth/me'),
}

export function crudApi<T>(path: string) {
  return {
    list: (params: object = {}) => api<T[]>(`${path}${query(params)}`),
    get: (id: string) => api<T>(`${path}/${id}`),
    create: (body: unknown) => api<T>(path, 'POST', body),
    update: (id: string, body: unknown) => api<T>(`${path}/${id}`, 'PUT', body),
    remove: (id: string) => api<void>(`${path}/${id}`, 'DELETE'),
  }
}

export const productsApi = {
  ...crudApi<Product>('/products'),
  moveStock: (id: string, body: { type: string; quantity: number; reason: string }) =>
    api<Product>(`/products/${id}/stock-movements`, 'POST', body),
}

export const workOrdersApi = {
  list: (params: object) => api<WorkOrder[]>(`/work-orders${query(params)}`),
  get: (id: string) => api<WorkOrder>(`/work-orders/${id}`),
  create: (body: WorkOrderInput) => api<WorkOrder>('/work-orders', 'POST', body),
  update: (id: string, body: WorkOrderInput) => api<WorkOrder>(`/work-orders/${id}`, 'PUT', body),
  changeStatus: (id: string, status: WorkOrderStatus, paymentMethod?: PaymentMethod) =>
    api<WorkOrder>(`/work-orders/${id}/status`, 'PATCH', { status, paymentMethod }),
  approve: (id: string, body: ApprovalInput) => api<WorkOrder>(`/work-orders/${id}/approve`, 'POST', body),
  refuse: (id: string, note: string) => api<WorkOrder>(`/work-orders/${id}/refuse`, 'POST', { note }),
  remove: (id: string) => api<void>(`/work-orders/${id}`, 'DELETE'),
}

export const cashApi = {
  current: () => api<CashDetail | null>('/cash-registers/current'),
  detail: (id: string) => api<CashDetail>(`/cash-registers/${id}`),
  closed: () => api<CashRegister[]>('/cash-registers'),
  open: (openingBalanceCents: number) => api<CashRegister>('/cash-registers/open', 'POST', { openingBalanceCents }),
  close: (id: string, countedCashCents: number) =>
    api<CashRegister>(`/cash-registers/${id}/close`, 'POST', { countedCashCents }),
  remove: (id: string) => api<void>(`/cash-registers/${id}?confirm=EXCLUIR`, 'DELETE'),
  addMovement: (id: string, body: MovementInput) => api(`/cash-registers/${id}/movements`, 'POST', body),
  updateMovement: (id: string, body: MovementInput) => api(`/cash-movements/${id}`, 'PUT', body),
  removeMovement: (id: string) => api<void>(`/cash-movements/${id}`, 'DELETE'),
  pendingOrders: () => api<WorkOrder[]>('/cash-registers/pending-work-orders'),
  launchOrders: (id: string, workOrderIds: string[], paymentMethod: PaymentMethod) =>
    api<void>(`/cash-registers/${id}/work-orders`, 'POST', { workOrderIds, paymentMethod }),
}

export const dashboardApi = { summary: () => api<Dashboard>('/dashboard/summary') }
export const usersApi = crudApi<User>('/users')
export const auditApi = { list: () => api<AuditLog[]>('/audit-logs') }
export const companiesApi = {
  ...crudApi<Company>('/companies'),
  resetPassword: (id: string, body: unknown) => api<void>(`/companies/${id}/reset-password`, 'POST', body),
}
