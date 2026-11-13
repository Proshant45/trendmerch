"use client"

import { EyeIcon, EyeOffIcon, Loader2Icon, LockIcon, MailIcon } from "lucide-react"
import * as React from "react"

import { Button } from "@/components/ui/button"
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group"
import { loginAdminAction } from "@/features/auth/actions/admin-session"
import { initialLoginActionState } from "@/features/auth/admin-session-state"

export function AdminLoginForm() {
  const [showPassword, setShowPassword] = React.useState(false)
  const [state, formAction, isPending] = React.useActionState(
    loginAdminAction,
    initialLoginActionState
  )

  return (
    <form
      className="grid gap-5"
      action={formAction}
      noValidate
    >
      <FieldGroup>
        <Field data-invalid={Boolean(state.fieldErrors?.email)}>
          <FieldLabel htmlFor="admin-login-email">Email</FieldLabel>
          <InputGroup>
            <InputGroupAddon>
              <MailIcon aria-hidden="true" />
            </InputGroupAddon>
            <InputGroupInput
              id="admin-login-email"
              name="email"
              type="email"
              placeholder="admin@example.com"
              autoComplete="email"
              aria-invalid={Boolean(state.fieldErrors?.email)}
              disabled={isPending}
              required
            />
          </InputGroup>
          <FieldError
            errors={state.fieldErrors?.email?.map((message) => ({ message }))}
          />
        </Field>

        <Field data-invalid={Boolean(state.fieldErrors?.password)}>
          <FieldLabel htmlFor="admin-login-password">Password</FieldLabel>
          <InputGroup>
            <InputGroupAddon>
              <LockIcon aria-hidden="true" />
            </InputGroupAddon>
            <InputGroupInput
              id="admin-login-password"
              name="password"
              type={showPassword ? "text" : "password"}
              placeholder="Enter password"
              autoComplete="current-password"
              aria-invalid={Boolean(state.fieldErrors?.password)}
              disabled={isPending}
              minLength={8}
              required
            />
            <InputGroupAddon align="inline-end">
              <InputGroupButton
                type="button"
                size="icon-xs"
                aria-label={showPassword ? "Hide password" : "Show password"}
                onClick={() => setShowPassword((current) => !current)}
                disabled={isPending}
              >
                {showPassword ? (
                  <EyeOffIcon aria-hidden="true" />
                ) : (
                  <EyeIcon aria-hidden="true" />
                )}
              </InputGroupButton>
            </InputGroupAddon>
          </InputGroup>
          <FieldError
            errors={state.fieldErrors?.password?.map((message) => ({
              message,
            }))}
          />
        </Field>
      </FieldGroup>

      {state.message && (
        <p
          className="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900"
          role="status"
        >
          {state.message}
        </p>
      )}

      <Button type="submit" size="lg" disabled={isPending}>
        {isPending && <Loader2Icon className="animate-spin" />}
        Sign in
      </Button>
    </form>
  )
}
