import { apiFetch } from "@/lib/api/client"

export type CustomerNotice = {
  id: string
  order_id?: string
  drop_id?: string
  event_type: string
  channel: string
  destination: string
  status: "pending" | "processing" | "failed" | "dead" | "delivered"
  attempt_count: number
  next_attempt_at: string
  last_error?: string
  delivered_at?: string
  created_at: string
}

export const listCustomerNotices = (token: string, status = "") => apiFetch<CustomerNotice[]>(`/admin/customer-notices${status ? `?status=${encodeURIComponent(status)}` : ""}`, { token })
export const retryCustomerNotice = (token: string, id: string) => apiFetch<void>(`/admin/customer-notices/${id}/retry`, { method: "POST", token })
