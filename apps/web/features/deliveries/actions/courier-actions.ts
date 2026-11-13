"use server"

import { revalidatePath } from "next/cache"
import { ApiError } from "@/lib/api/client"
import { bookPathaoDelivery, getPathaoAreas, getPathaoZones, quotePathaoDelivery, resyncPathaoDelivery, type CourierLocation, type CourierSelection } from "@/lib/api/courier"
import { requireAdminToken } from "@/lib/auth/session"

type Result<T> = { ok: true; data: T } | { ok: false; message: string }
const failure = (error: unknown, fallback: string): { ok: false; message: string } => ({ ok: false, message: error instanceof ApiError ? error.message : fallback })

export async function pathaoZonesAction(cityId: number): Promise<Result<CourierLocation[]>> {
  try { return { ok: true, data: await getPathaoZones(await requireAdminToken(), cityId) } }
  catch (error) { return failure(error, "Could not load Pathao zones.") }
}

export async function pathaoAreasAction(zoneId: number): Promise<Result<CourierLocation[]>> {
  try { return { ok: true, data: await getPathaoAreas(await requireAdminToken(), zoneId) } }
  catch (error) { return failure(error, "Could not load Pathao areas.") }
}

export async function quotePathaoAction(orderId: string, selection: CourierSelection) {
  try { return { ok: true as const, data: await quotePathaoDelivery(await requireAdminToken(), orderId, selection) } }
  catch (error) { return failure(error, "Could not calculate the Pathao fee.") }
}

export async function bookPathaoAction(orderId: string, selection: CourierSelection, idempotencyKey: string) {
  try {
    const data = await bookPathaoDelivery(await requireAdminToken(), orderId, selection, idempotencyKey)
    revalidatePath(`/admin/orders/${orderId}`); revalidatePath("/admin/orders")
    return { ok: true as const, data }
  } catch (error) { return failure(error, "Could not book the Pathao delivery.") }
}

export async function resyncPathaoAction(orderId: string, deliveryId: string, consignmentId?: string) {
  try {
    const data = await resyncPathaoDelivery(await requireAdminToken(), deliveryId, consignmentId)
    revalidatePath(`/admin/orders/${orderId}`); revalidatePath("/admin/orders")
    return { ok: true as const, data }
  } catch (error) { return failure(error, "Could not resync the Pathao delivery.") }
}
