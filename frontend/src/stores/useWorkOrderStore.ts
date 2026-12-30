import { defineStore } from 'pinia'
import { ref, shallowRef } from 'vue'
import { approvalUrl } from '@/features/approvalLink'
import { workOrdersApi } from '@/services/endpoints'
import type {
  ApprovalInput,
  MessageKind,
  MessagePreview,
  InspectionInput,
  PaymentInput,
  SettlementInput,
  WorkOrder,
  WorkOrderInput,
  WorkOrderStatus,
} from '@/types/models'
import { pagedList } from './pagedList'

export const useWorkOrderStore = defineStore('workOrders', () => {
  const current = shallowRef<WorkOrder | null>(null)
  const loading = ref(false)
  const error = ref('')
  const list = pagedList(workOrdersApi.list, loading, error)

  async function open(id: string) {
    current.value = null
    loading.value = true
    error.value = ''
    try {
      current.value = await workOrdersApi.get(id)
    } catch (e) {
      error.value = (e as Error).message
    } finally {
      loading.value = false
    }
  }
  async function save(id: string | null, body: WorkOrderInput) {
    current.value = id ? await workOrdersApi.update(id, body) : await workOrdersApi.create(body)
    return current.value
  }
  async function changeStatus(id: string, status: WorkOrderStatus, settlement?: SettlementInput) {
    current.value = await workOrdersApi.changeStatus(id, status, settlement)
  }
  async function pay(id: string, body: PaymentInput) {
    current.value = await workOrdersApi.pay(id, body)
  }
  async function refund(id: string, body: PaymentInput) {
    current.value = await workOrdersApi.refund(id, body)
  }
  async function approve(id: string, body: ApprovalInput) {
    current.value = await workOrdersApi.approve(id, body)
  }
  async function refuse(id: string, note: string) {
    current.value = await workOrdersApi.refuse(id, note)
  }
  /** Gera o link do cliente e devolve o endereço, que não dá para consultar depois. */
  async function createApprovalLink(id: string, updatedAt: string) {
    const { token, workOrder } = await workOrdersApi.createApprovalLink(id, updatedAt)
    current.value = workOrder
    return approvalUrl(token)
  }
  async function revokeApprovalLink(id: string) {
    current.value = await workOrdersApi.revokeApprovalLink(id)
  }
  const previewMessage = (id: string, kind: MessageKind) => workOrdersApi.previewMessage(id, kind)
  async function sendMessage(id: string, { kind, updatedAt }: MessagePreview) {
    current.value = await workOrdersApi.sendMessage(id, kind, updatedAt)
  }
  async function saveInspection(id: string, body: InspectionInput) {
    current.value = await workOrdersApi.saveInspection(id, body)
  }
  async function addPhoto(id: string, jpeg: Blob, item = '') {
    current.value = await workOrdersApi.addPhoto(id, jpeg, item)
  }
  async function removePhoto(id: string, photoId: string) {
    current.value = await workOrdersApi.removePhoto(id, photoId)
  }
  const remove = (id: string) => workOrdersApi.remove(id)
  return {
    ...list,
    current,
    open,
    save,
    changeStatus,
    pay,
    refund,
    approve,
    refuse,
    createApprovalLink,
    revokeApprovalLink,
    previewMessage,
    sendMessage,
    saveInspection,
    addPhoto,
    removePhoto,
    remove,
  }
})
