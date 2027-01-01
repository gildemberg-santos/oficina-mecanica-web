import type {
  Account,
  ApprovalInput,
  ApprovalLinkResult,
  AuditLog,
  CardFees,
  CashDetail,
  CashRegister,
  CatalogItem,
  Company,
  CompanyOverview,
  Dashboard,
  DashboardCharts,
  FeatureStatus,
  InspectionInput,
  MessageKind,
  MessagePreview,
  MovementInput,
  PasswordChange,
  PaymentInput,
  PaymentMethod,
  Product,
  ProductGroup,
  PublicBudget,
  Receivable,
  SettlementInput,
  User,
  WorkOrder,
  WorkOrderInput,
  WorkOrderStatus,
} from '@/types/models'
import { api, apiList, BASE, query } from './http'

export const authApi = {
  login: (email: string, password: string) => api<Account>('/auth/login', 'POST', { email, password }),
  logout: () => api<void>('/auth/logout', 'POST'),
  changePassword: (body: PasswordChange) => api<void>('/auth/password', 'POST', body),
  me: () => api<Account>('/auth/me'),
  leaveCompany: () => api<Account>('/auth/leave-company', 'POST'),
  setCardFees: (body: CardFees) => api<Company>('/company/card-fees', 'PUT', body),
  setLogo: (png: Blob) => api<Company>('/company/logo', 'PUT', png),
  removeLogo: () => api<Company>('/company/logo', 'DELETE'),
  /** O id na URL faz o navegador buscar de novo quando a logo muda. */
  logoUrl: (logoId: string) => `${BASE}/company/logo?v=${logoId}`,
}

export function crudApi<T>(path: string) {
  return {
    list: (params: object = {}) => apiList<T>(path, params),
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

export const productGroupsApi = crudApi<ProductGroup>('/product-groups')

export const catalogApi = {
  search: (q: string) => api<CatalogItem[]>(`/catalog-items?q=${encodeURIComponent(q)}`),
}

export const workOrdersApi = {
  list: (params: object) => apiList<WorkOrder>('/work-orders', params),
  get: (id: string) => api<WorkOrder>(`/work-orders/${id}`),
  create: (body: WorkOrderInput) => api<WorkOrder>('/work-orders', 'POST', body),
  update: (id: string, body: WorkOrderInput) => api<WorkOrder>(`/work-orders/${id}`, 'PUT', body),
  changeStatus: (id: string, status: WorkOrderStatus, settlement?: SettlementInput) =>
    api<WorkOrder>(`/work-orders/${id}/status`, 'PATCH', { status, ...settlement }),
  pay: (id: string, body: PaymentInput) => api<WorkOrder>(`/work-orders/${id}/payments`, 'POST', body),
  refund: (id: string, body: PaymentInput) => api<WorkOrder>(`/work-orders/${id}/refunds`, 'POST', body),
  approve: (id: string, body: ApprovalInput) => api<WorkOrder>(`/work-orders/${id}/approve`, 'POST', body),
  refuse: (id: string, note: string) => api<WorkOrder>(`/work-orders/${id}/refuse`, 'POST', { note }),
  createApprovalLink: (id: string, updatedAt: string) =>
    api<ApprovalLinkResult>(`/work-orders/${id}/approval-link`, 'POST', { updatedAt }),
  revokeApprovalLink: (id: string) => api<WorkOrder>(`/work-orders/${id}/approval-link`, 'DELETE'),
  previewMessage: (id: string, kind: MessageKind) => api<MessagePreview>(`/work-orders/${id}/messages/${kind}`),
  sendMessage: (id: string, kind: MessageKind, updatedAt: string) =>
    api<WorkOrder>(`/work-orders/${id}/messages/${kind}`, 'POST', { updatedAt }),
  saveInspection: (id: string, body: InspectionInput) => api<WorkOrder>(`/work-orders/${id}/inspection`, 'PUT', body),
  addPhoto: (id: string, jpeg: Blob, item: string) =>
    api<WorkOrder>(`/work-orders/${id}/inspection/photos${query({ item })}`, 'POST', jpeg),
  removePhoto: (id: string, photoId: string) =>
    api<WorkOrder>(`/work-orders/${id}/inspection/photos/${photoId}`, 'DELETE'),
  photoUrl: (id: string, photoId: string) => `${BASE}/work-orders/${id}/inspection/photos/${photoId}`,
  remove: (id: string) => api<void>(`/work-orders/${id}`, 'DELETE'),
}

/** Acesso do cliente da oficina, sem login. O token vai no cabeçalho para não aparecer em logs. */
export const publicBudgetApi = {
  get: (token: string) => api<PublicBudget>('/public/budget', 'GET', undefined, { 'X-Budget-Token': token }),
  approve: (token: string, body: ApprovalInput) =>
    api<PublicBudget>('/public/budget/approve', 'POST', body, { 'X-Budget-Token': token }),
  refuse: (token: string, body: Omit<ApprovalInput, 'approvedItems'>) =>
    api<PublicBudget>('/public/budget/refuse', 'POST', body, { 'X-Budget-Token': token }),
}

export const cashApi = {
  current: () => api<CashDetail | null>('/cash-registers/current'),
  detail: (id: string) => api<CashDetail>(`/cash-registers/${id}`),
  closed: (params: object) => apiList<CashRegister>('/cash-registers', params),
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

export const receivablesApi = {
  list: (params: object) => apiList<Receivable>('/receivables', params),
  receive: (id: string, body: PaymentInput) => api<Receivable>(`/receivables/${id}/payments`, 'POST', body),
  reschedule: (id: string, dueDate: string) => api<Receivable>(`/receivables/${id}`, 'PUT', { dueDate }),
}

export const dashboardApi = {
  summary: () => api<Dashboard>('/dashboard/summary'),
  /** Só o dono. */
  charts: () => api<DashboardCharts>('/dashboard/charts'),
}
export const usersApi = crudApi<User>('/users')
export const auditApi = { list: () => api<AuditLog[]>('/audit-logs') }
/** Chaves das funcionalidades, só do administrador. */
export const featuresApi = {
  list: () => api<FeatureStatus[]>('/features'),
  set: (key: string, enabled: boolean) => api<void>(`/features/${key}`, 'PUT', { enabled }),
  setCompany: (id: string, features: Record<string, boolean>) =>
    api<void>(`/companies/${id}/features`, 'PUT', { features }),
}
export const companiesApi = {
  ...crudApi<CompanyOverview>('/companies'),
  resetPassword: (id: string, body: unknown) => api<void>(`/companies/${id}/reset-password`, 'POST', body),
  access: (id: string) => api<Account>(`/companies/${id}/access`, 'POST'),
}
