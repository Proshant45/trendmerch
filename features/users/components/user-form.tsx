"use client"

import { Loader2Icon } from "lucide-react"
import { useActionState } from "react"

import { Button } from "@/components/ui/button"
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import {
  STAFF_ROLES,
  USER_STATUSES,
  staffRoleLabels,
  type AdminUser,
  userStatusLabels,
} from "@/lib/domain/users"
import {
  initialUserFormState,
  type UserFormState,
} from "@/features/users/user-form-state"

type UserFormAction = (
  state: UserFormState,
  formData: FormData
) => Promise<UserFormState>

const selectClassName =
  "h-8 w-full rounded-lg border border-input bg-transparent px-2.5 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-50"

export function UserForm({
  action,
  user,
  mode,
}: {
  action: UserFormAction
  user?: AdminUser
  mode: "create" | "edit"
}) {
  const [state, formAction, isPending] = useActionState(
    action,
    initialUserFormState
  )

  return (
    <form action={formAction} className="grid gap-5">
      <FieldGroup>
        <Field data-invalid={Boolean(state.fieldErrors?.name)}>
          <FieldLabel htmlFor="user-name">Name</FieldLabel>
          <Input
            id="user-name"
            name="name"
            defaultValue={user?.name}
            autoComplete="name"
            disabled={isPending}
            required
          />
          <FieldError
            errors={state.fieldErrors?.name?.map((message) => ({ message }))}
          />
        </Field>

        <Field data-invalid={Boolean(state.fieldErrors?.email)}>
          <FieldLabel htmlFor="user-email">Email</FieldLabel>
          <Input
            id="user-email"
            name="email"
            type="email"
            defaultValue={user?.email}
            autoComplete="email"
            disabled={isPending}
            required
          />
          <FieldError
            errors={state.fieldErrors?.email?.map((message) => ({ message }))}
          />
        </Field>

        {mode === "create" && (
          <Field data-invalid={Boolean(state.fieldErrors?.password)}>
            <FieldLabel htmlFor="user-password">Password</FieldLabel>
            <Input
              id="user-password"
              name="password"
              type="password"
              autoComplete="new-password"
              disabled={isPending}
              minLength={8}
              required
            />
            <FieldError
              errors={state.fieldErrors?.password?.map((message) => ({
                message,
              }))}
            />
          </Field>
        )}

        <div className="grid gap-5 sm:grid-cols-2">
          <Field data-invalid={Boolean(state.fieldErrors?.role)}>
            <FieldLabel htmlFor="user-role">Role</FieldLabel>
            <select
              id="user-role"
              name="role"
              defaultValue={user?.role ?? "manager"}
              className={selectClassName}
              disabled={isPending}
              required
            >
              {STAFF_ROLES.map((role) => (
                <option key={role} value={role}>
                  {staffRoleLabels[role]}
                </option>
              ))}
            </select>
            <FieldError
              errors={state.fieldErrors?.role?.map((message) => ({ message }))}
            />
          </Field>

          <Field data-invalid={Boolean(state.fieldErrors?.status)}>
            <FieldLabel htmlFor="user-status">Status</FieldLabel>
            <select
              id="user-status"
              name="status"
              defaultValue={user?.status ?? "active"}
              className={selectClassName}
              disabled={isPending}
              required
            >
              {USER_STATUSES.map((status) => (
                <option key={status} value={status}>
                  {userStatusLabels[status]}
                </option>
              ))}
            </select>
            <FieldError
              errors={state.fieldErrors?.status?.map((message) => ({
                message,
              }))}
            />
          </Field>
        </div>
      </FieldGroup>

      {state.message && (
        <p
          className="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900"
          role="status"
        >
          {state.message}
        </p>
      )}

      <div className="flex justify-end">
        <Button type="submit" disabled={isPending}>
          {isPending && <Loader2Icon className="animate-spin" />}
          {mode === "create" ? "Create user" : "Save changes"}
        </Button>
      </div>
    </form>
  )
}
