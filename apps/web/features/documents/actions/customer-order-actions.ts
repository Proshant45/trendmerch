"use server"

import { revalidatePath } from "next/cache"
import { z } from "zod"

import {
  cancelMyOrder,
  getMyOrder,
  submitPaymentAttempt,
  decideMyProductionSubstitution,
} from "@/lib/api/customer"
import { requireCustomerToken } from "@/lib/auth/customer-session"

const paymentSchema = z.object({
  orderId: z.string().uuid(),
  method: z.enum(["bkash_manual", "nagad_manual"]),
  senderPhone: z.string().trim().min(10).max(20),
  externalReference: z.string().trim().min(3).max(100),
  replacesAttemptId: z.string().uuid().optional(),
})

export async function submitCustomerPaymentAction(input: unknown) {
  const parsed = paymentSchema.safeParse(input)
  if (!parsed.success) {
    return { ok: false as const, message: "Enter a valid sender number and transaction ID." }
  }

  try {
    const token = await requireCustomerToken()
    const order = await getMyOrder(token, parsed.data.orderId)
    await submitPaymentAttempt(
      token,
      order.id,
      {
        method: parsed.data.method,
        amount:
          order.order_type === "preorder" && order.advance_required > 0
            ? order.advance_required
            : order.amount_due,
        sender_phone: parsed.data.senderPhone,
        external_reference: parsed.data.externalReference,
        replaces_attempt_id: parsed.data.replacesAttemptId,
      },
      crypto.randomUUID(),
    )
    revalidatePath(`/account/orders/${order.id}`)
    revalidatePath("/account")
    return { ok: true as const, message: "Payment submitted for verification." }
  } catch (error) {
    return {
      ok: false as const,
      message: error instanceof Error ? error.message : "Could not submit payment.",
    }
  }
}

export async function cancelCustomerOrderAction(orderId: string) {
  const parsed = z.string().uuid().safeParse(orderId)
  if (!parsed.success) return { ok: false as const, message: "Invalid order." }

  try {
    const token = await requireCustomerToken()
    const result = await cancelMyOrder(
      token,
      parsed.data,
      "customer_request",
      crypto.randomUUID(),
    )
    revalidatePath(`/account/orders/${parsed.data}`)
    revalidatePath("/account")
    return { ok: true as const, message: result.cancellation_pending ? "Cancellation requested. Awaiting payment verification." : "Order cancelled." }
  } catch (error) {
    return {
      ok: false as const,
      message: error instanceof Error ? error.message : "Could not cancel order.",
    }
  }
}

export async function decideCustomerSubstitutionAction(id: string, decision: "accepted" | "wait_replacement" | "cancelled") {
  try {
    await decideMyProductionSubstitution(await requireCustomerToken(), id, decision, `customer_${decision}`)
    revalidatePath("/account")
    return { ok: true as const, message: "Your production decision was recorded." }
  } catch (error) { return { ok: false as const, message: error instanceof Error ? error.message : "Could not record decision." } }
}
