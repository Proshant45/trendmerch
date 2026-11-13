import { apiFetch } from "@/lib/api/client"

export type ManualPaymentMethodCode = "bkash_manual" | "nagad_manual"

export type PublicManualPaymentMethod = {
  method: ManualPaymentMethodCode
  display_label: string
  destination: string
  instructions: string
}

export type AdminManualPaymentMethod = PublicManualPaymentMethod & {
  enabled: boolean
}

export async function listPublicManualPaymentMethods() {
  const response = await apiFetch<{ data: PublicManualPaymentMethod[] }>(
    "/manual-payment-methods",
  )
  return response.data
}

export async function listAdminManualPaymentMethods(token: string) {
  const response = await apiFetch<{ data: AdminManualPaymentMethod[] }>(
    "/admin/manual-payment-methods",
    { token },
  )
  return response.data
}

export async function updateManualPaymentMethods(
  token: string,
  methods: AdminManualPaymentMethod[],
) {
  const response = await apiFetch<{ data: AdminManualPaymentMethod[] }>(
    "/admin/manual-payment-methods",
    { method: "PUT", token, body: JSON.stringify({ methods }) },
  )
  return response.data
}
