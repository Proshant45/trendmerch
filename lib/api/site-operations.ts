import { apiFetch } from "@/lib/api/client"

export type StorefrontAnnouncement = { id: string; message: string; action_label?: string; action_url?: string; enabled: boolean; starts_at?: string; ends_at?: string; sort_order: number }
export type BusinessSocialLink = { id: string; platform: "facebook" | "instagram" | "tiktok" | "youtube" | "whatsapp"; url: string; enabled: boolean; sort_order: number }
export type PublicBusinessProfile = { trading_name: string; address: string; phone: string; email?: string; logo_url?: string; trade_license_number?: string; social_links: BusinessSocialLink[] }
export type StorefrontConfiguration = { business_profile?: PublicBusinessProfile; announcements: StorefrontAnnouncement[] }

export type AdminAnnouncement = StorefrontAnnouncement & { created_at: string; updated_at: string }
export type AnnouncementInput = Omit<AdminAnnouncement, "id" | "created_at" | "updated_at">
export type EmailSubscription = { id: string; email: string; status: "active" | "unsubscribed"; source: string; consented_at: string; unsubscribed_at?: string; created_at: string; updated_at: string }
export type SupportStatus = "open" | "in_progress" | "waiting_for_customer" | "resolved" | "closed" | "rejected"
export type SupportRequest = { id: string; reference_number: string; customer_id?: string; order_id?: string; claimed_order_number?: string; name: string; email: string; phone_raw: string; phone_normalized: string; category: string; message: string; status: SupportStatus; priority: "low" | "normal" | "high" | "urgent"; rejection_disposition?: string; assigned_user_id?: string; next_follow_up_at?: string; created_at: string; updated_at: string; entries?: SupportEntry[] }
export type SupportEntry = { id: string; entry_type: "internal_note" | "contact_event"; body: string; channel?: string; outcome?: string; created_by: string; created_at: string }

export const getStorefrontConfiguration = () => apiFetch<StorefrontConfiguration>("/storefront/configuration", { next: { revalidate: 60 } })
export const subscribeEmail = (email: string) => apiFetch<{ message: string }>("/email-subscriptions", { method: "POST", body: JSON.stringify({ email, source: "footer" }) })
export const createSupportRequest = (input: { name: string; email: string; phone: string; category: string; message: string; claimed_order_number?: string }) => apiFetch<{ reference_number: string }>("/support-requests", { method: "POST", body: JSON.stringify(input) })
export const createMySupportRequest = (token:string,input: { name: string; email: string; phone: string; category: string; message: string; claimed_order_number?: string }) => apiFetch<{ reference_number: string }>("/customer/me/support-requests", { method: "POST", token, body: JSON.stringify(input) })
export const unsubscribeEmail = (token:string) => apiFetch<{message:string}>(`/email-subscriptions/unsubscribe/${encodeURIComponent(token)}`,{method:"POST"})
export async function listAnnouncements(token: string) { return (await apiFetch<{ data: AdminAnnouncement[] }>("/admin/storefront-announcements", { token })).data }
export const createAnnouncement = (token: string, input: AnnouncementInput) => apiFetch<AdminAnnouncement>("/admin/storefront-announcements", { method: "POST", token, body: JSON.stringify(input) })
export const updateAnnouncement = (token: string, id: string, input: AnnouncementInput) => apiFetch<AdminAnnouncement>(`/admin/storefront-announcements/${id}`, { method: "PUT", token, body: JSON.stringify(input) })
export const deleteAnnouncement = (token: string, id: string) => apiFetch<void>(`/admin/storefront-announcements/${id}`, { method: "DELETE", token })
export const reorderAnnouncements = (token: string, ids: string[]) => apiFetch<void>("/admin/storefront-announcements/order", { method: "PUT", token, body: JSON.stringify({ ids }) })
export async function listSocialLinks(token: string) { return (await apiFetch<{ data: BusinessSocialLink[] }>("/admin/business-profile/social-links", { token })).data }
export const createSocialLink = (token: string, input: Omit<BusinessSocialLink, "id">) => apiFetch<BusinessSocialLink>("/admin/business-profile/social-links", { method: "POST", token, body: JSON.stringify(input) })
export const updateSocialLink = (token: string, id: string, input: Omit<BusinessSocialLink, "id">) => apiFetch<BusinessSocialLink>(`/admin/business-profile/social-links/${id}`, { method: "PUT", token, body: JSON.stringify(input) })
export const deleteSocialLink = (token: string, id: string) => apiFetch<void>(`/admin/business-profile/social-links/${id}`, { method: "DELETE", token })
export const reorderSocialLinks = (token: string, ids: string[]) => apiFetch<void>("/admin/business-profile/social-links/order", { method: "PUT", token, body: JSON.stringify({ ids }) })
export async function listSubscriptions(token: string, query?: Record<string, string>) { return (await apiFetch<{ data: EmailSubscription[] }>("/admin/email-subscriptions", { token, query })).data }
export const unsubscribeSubscription = (token:string,id:string) => apiFetch<void>(`/admin/email-subscriptions/${id}/unsubscribe`,{method:"POST",token})
export const reactivateSubscription = (token:string,id:string,consent_source:string,consented_at:string) => apiFetch<void>(`/admin/email-subscriptions/${id}/reactivate`,{method:"POST",token,body:JSON.stringify({consent_source,consented_at})})
export async function listSupportRequests(token: string, query?: Record<string, string>) { return (await apiFetch<{ data: SupportRequest[] }>("/admin/support-requests", { token, query })).data }
export const getSupportRequest = (token: string, id: string) => apiFetch<SupportRequest>(`/admin/support-requests/${id}`, { token })
export const updateSupportRequest = (token: string, id: string, input: Record<string, unknown>) => apiFetch<SupportRequest>(`/admin/support-requests/${id}`, { method: "PUT", token, body: JSON.stringify(input) })
export const addSupportEntry = (token: string, id: string, input: Record<string, unknown>) => apiFetch<SupportEntry>(`/admin/support-requests/${id}/entries`, { method: "POST", token, body: JSON.stringify(input) })
