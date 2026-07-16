"use server"

import { revalidatePath } from "next/cache"

import { ApiError } from "@/lib/api/client"
import {
  completeProductionBatch,
  cancelProductionShortage,
  createProductionBatch,
  createVendor,
  createProductionSubstitution,
  decideProductionSubstitution,
  failProductionBatch,
  finalizeDrop,
  startProductionBatch,
  adjustProductionBatch,
  replaceProductionBatch,
  reviseProductionPlan,
  updateVendor,
} from "@/lib/api/drops"
import { requireAdminToken } from "@/lib/auth/session"

type Result = { ok: boolean; message: string }

function message(error: unknown, fallback: string) {
  return error instanceof ApiError ? error.message : fallback
}

export async function revisePlanAction(dropId: string, planId: string, items: Array<{ production_plan_item_id: string; quantity: number }>, reason: string): Promise<Result> {
  try {
    await reviseProductionPlan(await requireAdminToken(), planId, items, reason)
    refresh(dropId)
    return { ok: true, message: "Production plan revision created." }
  } catch (error) { return { ok: false, message: message(error, "Could not revise production plan.") } }
}

export async function updateVendorAction(dropId: string, vendor: import("@/lib/api/drops").Vendor, active: boolean): Promise<Result> {
  try {
    await updateVendor(await requireAdminToken(), vendor.id, { ...vendor, active })
    refresh(dropId)
    return { ok: true, message: active ? "Vendor activated." : "Vendor deactivated." }
  } catch (error) { return { ok: false, message: message(error, "Could not update vendor.") } }
}

export async function adjustBatchAction(dropId: string, batchId: string, items: Array<{ production_plan_item_id: string; quantity: number }>, reason: string): Promise<Result> {
  try {
    await adjustProductionBatch(await requireAdminToken(), batchId, items, reason)
    refresh(dropId)
    return { ok: true, message: "Draft batch adjusted." }
  } catch (error) { return { ok: false, message: message(error, "Could not adjust production batch.") } }
}

export async function replaceBatchAction(dropId: string, batchId: string, vendorId: string, items: Array<{ production_plan_item_id: string; quantity: number }>): Promise<Result> {
  try {
    await replaceProductionBatch(await requireAdminToken(), batchId, vendorId, items)
    refresh(dropId)
    return { ok: true, message: "Replacement production batch created." }
  } catch (error) { return { ok: false, message: message(error, "Could not replace production batch.") } }
}

function refresh(dropId: string) {
  revalidatePath("/admin/drops")
  revalidatePath(`/admin/drops/${dropId}`)
}

export async function finalizeDropAction(dropId: string, productIds: string[], reason: string): Promise<Result> {
  try {
    await finalizeDrop(await requireAdminToken(), dropId, productIds, reason)
    refresh(dropId)
    return { ok: true, message: "Drop finalized into an immutable production plan." }
  } catch (error) {
    return { ok: false, message: message(error, "Could not finalize drop.") }
  }
}

export async function createVendorAction(dropId: string, input: { code: string; name: string }): Promise<Result> {
  try {
    await createVendor(await requireAdminToken(), { ...input, contact_name: "", phone: "", email: "", notes: "", active: true })
    refresh(dropId)
    return { ok: true, message: "Vendor created." }
  } catch (error) {
    return { ok: false, message: message(error, "Could not create vendor.") }
  }
}

export async function createBatchAction(dropId: string, planId: string, vendorId: string, items: Array<{ production_plan_item_id: string; quantity: number }>): Promise<Result> {
  try {
    await createProductionBatch(await requireAdminToken(), planId, vendorId, items)
    refresh(dropId)
    return { ok: true, message: "Production batch created." }
  } catch (error) {
    return { ok: false, message: message(error, "Could not create production batch.") }
  }
}

export async function startBatchAction(dropId: string, batchId: string): Promise<Result> {
  try {
    await startProductionBatch(await requireAdminToken(), batchId)
    refresh(dropId)
    return { ok: true, message: "Production batch started." }
  } catch (error) {
    return { ok: false, message: message(error, "Could not start production batch.") }
  }
}

export async function failBatchAction(dropId: string, batchId: string, reason: string): Promise<Result> {
  try {
    await failProductionBatch(await requireAdminToken(), batchId, reason)
    refresh(dropId)
    return { ok: true, message: "Production batch marked failed." }
  } catch (error) {
    return { ok: false, message: message(error, "Could not fail production batch.") }
  }
}

export async function completeBatchAction(dropId: string, batchId: string, outcomes: Array<{ production_batch_item_id: string; accepted_quantity: number; rejected_quantity: number; surplus_quantity: number }>, reason: string): Promise<Result> {
  try {
    await completeProductionBatch(await requireAdminToken(), batchId, outcomes, reason)
    refresh(dropId)
    return { ok: true, message: "Production outcome recorded." }
  } catch (error) {
    return { ok: false, message: message(error, "Could not complete production batch.") }
  }
}

export async function cancelShortageAction(dropId: string, planItemId: string, quantity: number, reason: string): Promise<Result> {
  try {
    await cancelProductionShortage(await requireAdminToken(), planItemId, quantity, reason)
    refresh(dropId)
    return { ok: true, message: "Shortage cancelled and refund obligation recalculated." }
  } catch (error) { return { ok: false, message: message(error, "Could not cancel shortage.") } }
}

export async function createSubstitutionAction(dropId: string, allocationId: string, input: { replacement_variant_id: string; quantity: number; contact_evidence: string; reason: string; deadline: string; price_adjustment: number }): Promise<Result> {
  try {
    await createProductionSubstitution(await requireAdminToken(), allocationId, input)
    refresh(dropId)
    return { ok: true, message: "Customer substitution requested." }
  } catch (error) { return { ok: false, message: message(error, "Could not request substitution.") } }
}

export async function decideSubstitutionAction(dropId: string, substitutionId: string, decision: "accepted" | "wait_replacement" | "cancelled", evidence: string, reason: string): Promise<Result> {
  try {
    await decideProductionSubstitution(await requireAdminToken(), substitutionId, decision, evidence, reason)
    refresh(dropId)
    return { ok: true, message: "Substitution decision recorded." }
  } catch (error) { return { ok: false, message: message(error, "Could not record substitution decision.") } }
}
