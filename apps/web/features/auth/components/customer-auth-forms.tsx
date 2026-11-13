"use client"

import * as React from "react"
import Link from "next/link"
import {
  EyeIcon,
  EyeOffIcon,
  Loader2Icon,
  LockKeyholeIcon,
  MailIcon,
} from "lucide-react"

import { Button } from "@/components/ui/button"
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group"
import {
  completePasswordResetAction,
  loginCustomerEmailAction,
  registerCustomerAction,
  requestPasswordResetAction,
  requestPhoneLoginAction,
  verifyPasswordResetAction,
  verifyPhoneLoginAction,
  verifyRegistrationAction,
} from "@/features/auth/actions/customer-session"
import {
  initialCustomerAuthState,
  type CustomerAuthActionState,
} from "@/features/auth/customer-auth-state"

const inputGroupClass = "h-11 rounded-lg bg-background focus-within:border-brand-accent-ink focus-within:ring-2 focus-within:ring-brand-accent-ink/20"
const submitClass = "mt-1 h-11 w-full font-semibold"

function omitLocalPhoneZero(event: React.FormEvent<HTMLInputElement>) {
  if (event.currentTarget.value.startsWith("0")) {
    event.currentTarget.value = event.currentTarget.value.slice(1)
  }
}

function GlobalMessage({ message }: { message?: string }) {
  return (
    <div aria-live="polite" aria-atomic="true" className="min-h-0">
      {message ? (
        <p className="rounded-lg bg-destructive/7 px-3 py-2.5 text-sm leading-5 text-destructive ring-1 ring-destructive/20" role="alert">
          {message}
        </p>
      ) : null}
    </div>
  )
}

function SubmitButton({ pending, children }: { pending: boolean; children: React.ReactNode }) {
  return (
    <Button type="submit" size="lg" className={submitClass} disabled={pending}>
      {pending ? <Loader2Icon className="animate-spin" aria-hidden /> : null}
      {children}
    </Button>
  )
}

function PasswordField({
  id,
  name,
  label,
  autoComplete,
  error,
  pending,
  clearSignal,
}: {
  id: string
  name: string
  label: string
  autoComplete: "current-password" | "new-password"
  error?: string[]
  pending: boolean
  clearSignal: CustomerAuthActionState
}) {
  const [visible, setVisible] = React.useState(false)
  const inputRef = React.useRef<HTMLInputElement>(null)

  React.useEffect(() => {
    if (clearSignal.message && inputRef.current) inputRef.current.value = ""
  }, [clearSignal])

  return (
    <Field data-invalid={Boolean(error)}>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <InputGroup className={inputGroupClass}>
        <InputGroupAddon><LockKeyholeIcon aria-hidden /></InputGroupAddon>
        <InputGroupInput
          id={id}
          ref={inputRef}
          name={name}
          type={visible ? "text" : "password"}
          autoComplete={autoComplete}
          aria-invalid={Boolean(error)}
          disabled={pending}
          minLength={8}
          maxLength={72}
          required
        />
        <InputGroupAddon align="inline-end">
          <InputGroupButton
            type="button"
            size="icon-sm"
            aria-label={visible ? `Hide ${label.toLowerCase()}` : `Show ${label.toLowerCase()}`}
            onClick={() => setVisible((current) => !current)}
            disabled={pending}
          >
            {visible ? <EyeOffIcon aria-hidden /> : <EyeIcon aria-hidden />}
          </InputGroupButton>
        </InputGroupAddon>
      </InputGroup>
      <FieldError errors={error?.map((message) => ({ message }))} />
    </Field>
  )
}

function EmailField({ state, pending, defaultValue }: { state: CustomerAuthActionState; pending: boolean; defaultValue?: string }) {
  const error = state.fieldErrors?.email
  return (
    <Field data-invalid={Boolean(error)}>
      <FieldLabel htmlFor="customer-auth-email">Email address</FieldLabel>
      <InputGroup className={inputGroupClass}>
        <InputGroupAddon><MailIcon aria-hidden /></InputGroupAddon>
        <InputGroupInput
          key={state.message || "email"}
          id="customer-auth-email"
          name="email"
          type="email"
          defaultValue={state.values?.email ?? defaultValue}
          autoComplete="email"
          inputMode="email"
          aria-invalid={Boolean(error)}
          disabled={pending}
          required
        />
      </InputGroup>
      <FieldError errors={error?.map((message) => ({ message }))} />
    </Field>
  )
}

export function PhoneRequestForm({ returnTo, defaultPhone = "" }: { returnTo: string; defaultPhone?: string }) {
  const [state, action, pending] = React.useActionState(requestPhoneLoginAction, initialCustomerAuthState)
  const error = state.fieldErrors?.phone
  return (
    <form action={action} className="grid gap-5" noValidate>
      <input type="hidden" name="returnTo" value={returnTo} />
      <Field data-invalid={Boolean(error)}>
        <FieldLabel htmlFor="customer-phone">Mobile number</FieldLabel>
        <InputGroup className={inputGroupClass}>
          <InputGroupAddon className="font-semibold text-foreground">+880</InputGroupAddon>
          <InputGroupInput
            key={state.message || "phone"}
            id="customer-phone"
            name="phone"
            type="tel"
            inputMode="numeric"
            pattern="[0-9]*"
            maxLength={11}
            defaultValue={state.values?.phone ?? defaultPhone}
            placeholder="1712345678"
            autoComplete="tel-national"
            onInput={omitLocalPhoneZero}
            aria-invalid={Boolean(error)}
            disabled={pending}
            required
          />
        </InputGroup>
        <FieldError errors={error?.map((message) => ({ message }))} />
      </Field>
      <GlobalMessage message={state.message} />
      <SubmitButton pending={pending}>Send verification code</SubmitButton>
    </form>
  )
}

export function EmailLoginForm({ returnTo }: { returnTo: string }) {
  const [state, action, pending] = React.useActionState(loginCustomerEmailAction, initialCustomerAuthState)
  return (
    <form action={action} className="grid gap-5" noValidate>
      <input type="hidden" name="returnTo" value={returnTo} />
      <FieldGroup>
        <EmailField state={state} pending={pending} />
        <PasswordField id="customer-login-password" name="password" label="Password" autoComplete="current-password" error={state.fieldErrors?.password} pending={pending} clearSignal={state} />
      </FieldGroup>
      <div className="flex items-center justify-between gap-4 text-sm">
        <label className="flex cursor-pointer items-center gap-2 text-foreground">
          <input name="rememberMe" type="checkbox" className="size-4 rounded border-input accent-foreground" disabled={pending} />
          Keep me signed in
        </label>
        <Link href={`/forgot-password?${new URLSearchParams({ returnTo }).toString()}`} className="font-semibold text-brand-accent-ink hover:underline hover:underline-offset-4">
          Forgot password?
        </Link>
      </div>
      <GlobalMessage message={state.message} />
      <SubmitButton pending={pending}>Sign in</SubmitButton>
    </form>
  )
}

export function RegisterForm({ returnTo, initialValues }: { returnTo: string; initialValues?: Partial<Record<"name" | "email" | "phone", string>> }) {
  const [state, action, pending] = React.useActionState(registerCustomerAction, { ...initialCustomerAuthState, values: initialValues })
  return (
    <form action={action} className="grid gap-5" noValidate>
      <input type="hidden" name="returnTo" value={returnTo} />
      <FieldGroup>
        <Field data-invalid={Boolean(state.fieldErrors?.name)}>
          <FieldLabel htmlFor="register-name">Full name</FieldLabel>
          <InputGroup className={inputGroupClass}>
            <InputGroupInput key={state.message || "name"} id="register-name" name="name" autoComplete="name" defaultValue={state.values?.name ?? initialValues?.name} aria-invalid={Boolean(state.fieldErrors?.name)} disabled={pending} required />
          </InputGroup>
          <FieldError errors={state.fieldErrors?.name?.map((message) => ({ message }))} />
        </Field>
        <EmailField state={state} pending={pending} defaultValue={initialValues?.email} />
        <Field data-invalid={Boolean(state.fieldErrors?.phone)}>
          <FieldLabel htmlFor="register-phone">Mobile number</FieldLabel>
          <InputGroup className={inputGroupClass}>
            <InputGroupAddon className="font-semibold text-foreground">+880</InputGroupAddon>
            <InputGroupInput key={state.message || "phone"} id="register-phone" name="phone" type="tel" inputMode="numeric" pattern="[0-9]*" maxLength={11} placeholder="1712345678" autoComplete="tel-national" defaultValue={state.values?.phone ?? initialValues?.phone} onInput={omitLocalPhoneZero} aria-invalid={Boolean(state.fieldErrors?.phone)} disabled={pending} required />
          </InputGroup>
          <FieldError errors={state.fieldErrors?.phone?.map((message) => ({ message }))} />
        </Field>
        <PasswordField id="register-password" name="password" label="Password" autoComplete="new-password" error={state.fieldErrors?.password} pending={pending} clearSignal={state} />
        <PasswordField id="register-confirm-password" name="confirmPassword" label="Confirm password" autoComplete="new-password" error={state.fieldErrors?.confirmPassword} pending={pending} clearSignal={state} />
      </FieldGroup>
      <GlobalMessage message={state.message} />
      <SubmitButton pending={pending}>Create account</SubmitButton>
    </form>
  )
}

type OTPKind = "phone" | "registration" | "reset"

const otpActions = {
  phone: verifyPhoneLoginAction,
  registration: verifyRegistrationAction,
  reset: verifyPasswordResetAction,
}

export function OTPVerificationForm({ kind }: { kind: OTPKind }) {
  const [state, action, pending] = React.useActionState(otpActions[kind], initialCustomerAuthState)
  const inputRef = React.useRef<HTMLInputElement>(null)

  React.useEffect(() => {
    if (state.message && inputRef.current) inputRef.current.value = ""
  }, [state])

  return (
    <form action={action} className="grid gap-5" noValidate>
      <Field data-invalid={Boolean(state.fieldErrors?.otp)}>
        <FieldLabel htmlFor={`${kind}-otp`}>Verification code</FieldLabel>
        <InputGroup className={inputGroupClass}>
          <InputGroupInput
            id={`${kind}-otp`}
            ref={inputRef}
            name="otp"
            type="text"
            inputMode="numeric"
            pattern="[0-9]*"
            autoComplete="one-time-code"
            maxLength={6}
            placeholder="000000"
            className="text-center font-mono text-lg font-semibold tracking-[0.35em] tabular-nums"
            aria-invalid={Boolean(state.fieldErrors?.otp)}
            disabled={pending}
            required
          />
        </InputGroup>
        <FieldError errors={state.fieldErrors?.otp?.map((message) => ({ message }))} />
      </Field>
      <GlobalMessage message={state.message} />
      <SubmitButton pending={pending}>{kind === "reset" ? "Continue" : "Verify and continue"}</SubmitButton>
    </form>
  )
}

export function ForgotPasswordForm({ returnTo, defaultEmail = "" }: { returnTo: string; defaultEmail?: string }) {
  const [state, action, pending] = React.useActionState(requestPasswordResetAction, { ...initialCustomerAuthState, values: { email: defaultEmail } })
  return (
    <form action={action} className="grid gap-5" noValidate>
      <input type="hidden" name="returnTo" value={returnTo} />
      <EmailField state={state} pending={pending} defaultValue={defaultEmail} />
      <GlobalMessage message={state.message} />
      <SubmitButton pending={pending}>Email me a reset code</SubmitButton>
    </form>
  )
}

export function NewPasswordForm() {
  const [state, action, pending] = React.useActionState(completePasswordResetAction, initialCustomerAuthState)
  return (
    <form action={action} className="grid gap-5" noValidate>
      <FieldGroup>
        <PasswordField id="reset-password" name="password" label="New password" autoComplete="new-password" error={state.fieldErrors?.password} pending={pending} clearSignal={state} />
        <PasswordField id="reset-confirm-password" name="confirmPassword" label="Confirm new password" autoComplete="new-password" error={state.fieldErrors?.confirmPassword} pending={pending} clearSignal={state} />
      </FieldGroup>
      <GlobalMessage message={state.message} />
      <SubmitButton pending={pending}>Reset password and sign in</SubmitButton>
    </form>
  )
}

export function ResendCode({ availableAt, action }: { availableAt: string; action: (state: CustomerAuthActionState, formData: FormData) => Promise<CustomerAuthActionState> }) {
  const [state, dispatch, pending] = React.useActionState(action, initialCustomerAuthState)
  const calculate = React.useCallback(() => Math.max(0, Math.ceil((new Date(availableAt).getTime() - Date.now()) / 1000)), [availableAt])
  const [seconds, setSeconds] = React.useState(calculate)
  React.useEffect(() => {
    if (seconds <= 0) return
    const timer = window.setInterval(() => setSeconds(calculate()), 1000)
    return () => window.clearInterval(timer)
  }, [calculate, seconds])
  return (
    <form action={dispatch} className="mt-4 grid gap-3 text-center">
      <GlobalMessage message={state.message} />
      <button type="submit" disabled={seconds > 0 || pending} aria-disabled={seconds > 0 || pending} className="rounded-sm text-sm font-semibold text-brand-accent-ink hover:underline hover:underline-offset-4 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:text-muted-foreground disabled:no-underline">
        {pending ? "Sending another code…" : seconds > 0 ? `Send another code in ${seconds}s` : "Send another code"}
      </button>
    </form>
  )
}
