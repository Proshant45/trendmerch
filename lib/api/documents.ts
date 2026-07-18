import { apiFetch } from "@/lib/api/client"

export type FinancialDocumentType =
  | "invoice"
  | "receipt"
  | "credit_note"
  | "refund_receipt"

export type FinancialDocumentStatus =
  | "due"
  | "partially_paid"
  | "paid"
  | "partially_credited"
  | "credited"
  | "issued"
  | "void"
  | "reversed"

export type FinancialDocumentSummary = {
  id: string
  order_id: string
  payment_id?: string
  parent_document_id?: string
  document_number: string
  document_type: FinancialDocumentType
  status: FinancialDocumentStatus
  currency: "BDT"
  amount: number
  reason?: string
  issued_at: string
}

export type BusinessProfile = {
  id: string
  trading_name: string
  legal_name?: string
  address: string
  phone: string
  email?: string
  logo_url?: string
  currency: "BDT"
  timezone: "Asia/Dhaka"
  tax_identifier?: string
  trade_license_number?: string
  tax_invoice_enabled: false
  created_at: string
  updated_at: string
}

export type BusinessProfileInput = Pick<
  BusinessProfile,
  "trading_name" | "address" | "phone"
> &
  Partial<
    Pick<
      BusinessProfile,
      "legal_name" | "email" | "logo_url" | "tax_identifier" | "trade_license_number"
    >
  >

export async function listAdminOrderDocuments(token: string, orderId: string) {
  const response = await apiFetch<{ data: FinancialDocumentSummary[] }>(
    `/admin/orders/${orderId}/documents`,
    { token },
  )
  return response.data
}

export async function listCustomerOrderDocuments(
  token: string,
  orderId: string,
) {
  const response = await apiFetch<{ data: FinancialDocumentSummary[] }>(
    `/customer/me/orders/${orderId}/documents`,
    { token },
  )
  return response.data
}

export function getBusinessProfile(token: string) {
  return apiFetch<BusinessProfile>("/admin/business-profile", { token })
}

export function updateBusinessProfile(
  token: string,
  input: BusinessProfileInput,
) {
  return apiFetch<BusinessProfile>("/admin/business-profile", {
    method: "PUT",
    token,
    body: JSON.stringify(input),
  })
}
