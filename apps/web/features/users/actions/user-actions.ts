"use server"

import { revalidatePath } from "next/cache"
import { redirect } from "next/navigation"
import * as z from "zod"

import { ApiError } from "@/lib/api/client"
import {
  createUser,
  deactivateUser,
  updateUser,
  updateUserPassword,
} from "@/lib/api/admin"
import { requireAdminToken } from "@/lib/auth/session"
import { STAFF_ROLES, USER_STATUSES } from "@/lib/domain/users"
import type { UserFormState } from "@/features/users/user-form-state"

const baseUserSchema = z.object({
  name: z.string().trim().min(1, "Name is required."),
  email: z.email("Enter a valid staff email."),
  role: z.enum(STAFF_ROLES),
  status: z.enum(USER_STATUSES),
})

const createUserSchema = baseUserSchema.extend({
  password: z.string().min(8, "Password must be at least 8 characters."),
})

const passwordSchema = z
  .object({
    password: z.string().min(8, "Password must be at least 8 characters."),
    confirmPassword: z.string().min(8, "Confirm the password."),
  })
  .refine((value) => value.password === value.confirmPassword, {
    message: "Passwords must match.",
    path: ["confirmPassword"],
  })

function apiMessage(error: unknown, fallback: string) {
  if (error instanceof ApiError) {
    return error.message
  }

  return fallback
}

export async function createUserAction(
  _state: UserFormState,
  formData: FormData
): Promise<UserFormState> {
  const parsed = createUserSchema.safeParse({
    name: formData.get("name"),
    email: formData.get("email"),
    password: formData.get("password"),
    role: formData.get("role"),
    status: formData.get("status"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  const token = await requireAdminToken()

  try {
    await createUser(token, parsed.data)
  } catch (error) {
    return {
      message: apiMessage(error, "Could not create staff user."),
    }
  }

  revalidatePath("/admin/users")
  redirect("/admin/users")
}

export async function updateUserAction(
  userId: string,
  _state: UserFormState,
  formData: FormData
): Promise<UserFormState> {
  const parsed = baseUserSchema.safeParse({
    name: formData.get("name"),
    email: formData.get("email"),
    role: formData.get("role"),
    status: formData.get("status"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  const token = await requireAdminToken()

  try {
    await updateUser(token, userId, parsed.data)
  } catch (error) {
    return {
      message: apiMessage(error, "Could not update staff user."),
    }
  }

  revalidatePath("/admin/users")
  revalidatePath(`/admin/users/${userId}/edit`)
  redirect("/admin/users")
}

export async function updateUserPasswordAction(
  userId: string,
  _state: UserFormState,
  formData: FormData
): Promise<UserFormState> {
  const parsed = passwordSchema.safeParse({
    password: formData.get("password"),
    confirmPassword: formData.get("confirmPassword"),
  })

  if (!parsed.success) {
    return {
      message: "Check the highlighted fields.",
      fieldErrors: parsed.error.flatten().fieldErrors,
    }
  }

  const token = await requireAdminToken()

  try {
    await updateUserPassword(token, userId, parsed.data.password)
  } catch (error) {
    return {
      message: apiMessage(error, "Could not update password."),
    }
  }

  return {
    message: "Password updated.",
    ok: true,
  }
}

export async function deactivateUserAction(userId: string) {
  const token = await requireAdminToken()
  await deactivateUser(token, userId)
  revalidatePath("/admin/users")
}
