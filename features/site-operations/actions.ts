"use server"

import { revalidatePath } from "next/cache"
import { z } from "zod"
import { addSupportEntry, createAnnouncement, createSocialLink, deleteAnnouncement, deleteSocialLink, reactivateSubscription, reorderAnnouncements, reorderSocialLinks, unsubscribeSubscription, updateAnnouncement, updateSocialLink, updateSupportRequest } from "@/lib/api/site-operations"
import { requireAdminToken } from "@/lib/auth/session"

const announcementSchema = z.object({ message: z.string().trim().min(1).max(240), action_label: z.string().trim().max(80).optional(), action_url: z.string().trim().optional(), enabled: z.boolean(), starts_at: z.string().optional(), ends_at: z.string().optional(), sort_order: z.number().int().min(0) })
export async function saveAnnouncementAction(id: string | null, input: unknown) { const parsed=announcementSchema.parse(input); const token=await requireAdminToken(); const body={...parsed,action_label:parsed.action_label||undefined,action_url:parsed.action_url||undefined,starts_at:parsed.starts_at||undefined,ends_at:parsed.ends_at||undefined}; if(id) await updateAnnouncement(token,id,body); else await createAnnouncement(token,body); revalidatePath("/admin/announcements") }
export async function deleteAnnouncementAction(id:string){await deleteAnnouncement(await requireAdminToken(),id);revalidatePath("/admin/announcements")}
export async function reorderAnnouncementsAction(ids:string[]){await reorderAnnouncements(await requireAdminToken(),ids);revalidatePath("/admin/announcements")}

const socialSchema=z.object({platform:z.enum(["facebook","instagram","tiktok","youtube","whatsapp"]),url:z.url(),enabled:z.boolean(),sort_order:z.number().int().min(0)})
export async function saveSocialLinkAction(id:string|null,input:unknown){const parsed=socialSchema.parse(input);const token=await requireAdminToken();if(id)await updateSocialLink(token,id,parsed);else await createSocialLink(token,parsed);revalidatePath("/admin/settings/business")}
export async function deleteSocialLinkAction(id:string){await deleteSocialLink(await requireAdminToken(),id);revalidatePath("/admin/settings/business")}
export async function reorderSocialLinksAction(ids:string[]){await reorderSocialLinks(await requireAdminToken(),ids);revalidatePath("/admin/settings/business")}

export async function updateSupportAction(id:string,input:Record<string,unknown>){await updateSupportRequest(await requireAdminToken(),id,input);revalidatePath(`/admin/support/${id}`);revalidatePath("/admin/support")}
export async function addSupportEntryAction(id:string,input:Record<string,unknown>){await addSupportEntry(await requireAdminToken(),id,input);revalidatePath(`/admin/support/${id}`)}
export async function setSubscriptionStatusAction(id:string,status:"active"|"unsubscribed",consentSource?:string){const token=await requireAdminToken();if(status==="unsubscribed")await unsubscribeSubscription(token,id);else {const source=z.string().trim().min(3).parse(consentSource);await reactivateSubscription(token,id,source,new Date().toISOString())}revalidatePath("/admin/subscribers")}
