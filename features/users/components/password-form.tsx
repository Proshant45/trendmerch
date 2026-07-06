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
  initialUserFormState,
  type UserFormState,
} from "@/features/users/user-form-state"

type PasswordFormAction = (
  state: UserFormState,
  formData: FormData
) => Promise<UserFormState>

export function PasswordForm({ action }: { action: PasswordFormAction }) {
  const [state, formAction, isPending] = useActionState(
    action,
    initialUserFormState
  )

  return (
    <form action={formAction} className="grid gap-5">
      <FieldGroup>
        <Field data-invalid={Boolean(state.fieldErrors?.password)}>
          <FieldLabel htmlFor="new-password">New password</FieldLabel>
          <Input
            id="new-password"
            name="password"
            type="password"
            autoComplete="new-password"
            minLength={8}
            disabled={isPending}
            required
          />
          <FieldError
            errors={state.fieldErrors?.password?.map((message) => ({
              message,
            }))}
          />
        </Field>

        <Field data-invalid={Boolean(state.fieldErrors?.confirmPassword)}>
          <FieldLabel htmlFor="confirm-password">Confirm password</FieldLabel>
          <Input
            id="confirm-password"
            name="confirmPassword"
            type="password"
            autoComplete="new-password"
            minLength={8}
            disabled={isPending}
            required
          />
          <FieldError
            errors={state.fieldErrors?.confirmPassword?.map((message) => ({
              message,
            }))}
          />
        </Field>
      </FieldGroup>

      {state.message && (
        <p
          className={
            state.ok
              ? "rounded-md border border-emerald-200 bg-emerald-50 px-3 py-2 text-sm text-emerald-800"
              : "rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900"
          }
          role="status"
        >
          {state.message}
        </p>
      )}

      <div className="flex justify-end">
        <Button type="submit" variant="outline" disabled={isPending}>
          {isPending && <Loader2Icon className="animate-spin" />}
          Update password
        </Button>
      </div>
    </form>
  )
}
