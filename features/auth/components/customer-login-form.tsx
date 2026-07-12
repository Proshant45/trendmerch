"use client"

import { ArrowLeft, KeyIcon, Loader2Icon, PhoneIcon } from "lucide-react"
import * as React from "react"
import { useRouter } from "next/navigation"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
  Field,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from "@/components/ui/input-group"
import { requestOTPAction, verifyOTPAction } from "@/features/auth/actions/customer-session"

export function CustomerLoginForm() {
  const router = useRouter()
  const [phone, setPhone] = React.useState("")
  const [step, setStep] = React.useState<"phone" | "otp">("phone")
  const [otpCode, setOtpCode] = React.useState("")
  const [isPending, setIsPending] = React.useState(false)

  // Use Server Actions manually in handlers to control UI transitions easily
  const handleRequestOTP = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setIsPending(true)

    const formData = new FormData()
    formData.append("phone", phone)

    try {
      const result = await requestOTPAction({ phone }, formData)
      if (result.success) {
        toast.success(result.message || "OTP sent!")
        setStep("otp")
      } else {
        toast.error(result.message || "Could not send OTP.")
      }
    } catch {
      toast.error("An unexpected error occurred.")
    } finally {
      setIsPending(false)
    }
  }

  const handleVerifyOTP = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setIsPending(true)

    const formData = new FormData()
    formData.append("phone", phone)
    formData.append("otp", otpCode)

    try {
      const result = await verifyOTPAction({ phone }, formData)
      // If verifyOTPAction redirects, it won't return anything here.
      // If it returns, it's due to validation/error.
      if (result && !result.success) {
        toast.error(result.message || "Invalid OTP code.")
      }
    } catch (error) {
      // In Next.js, redirect throws a special redirect error that should be ignored or let bubble,
      // but if we call it from Client Component directly, we must handle it.
      // Actually, verifyOTPAction calls redirect() on success.
      const err = error as { digest?: string }
      if (err && err.digest && err.digest.includes("NEXT_REDIRECT")) {
        router.push("/checkout")
        return
      }
      toast.error("Incorrect verification code.")
    } finally {
      setIsPending(false)
    }
  }

  if (step === "otp") {
    return (
      <form className="grid gap-5" onSubmit={handleVerifyOTP} noValidate>
        <button
          type="button"
          onClick={() => setStep("phone")}
          className="inline-flex items-center text-[10px] font-black uppercase tracking-widest text-zinc-500 hover:text-brand-accent-ink transition-colors self-start cursor-pointer mb-2"
        >
          <ArrowLeft className="mr-1.5 h-3.5 w-3.5" />
          Change Phone Number
        </button>

        <div className="space-y-1.5">
          <span className="text-[10px] font-mono text-zinc-500 block uppercase">
            VERIFICATION CODE SENT TO
          </span>
          <span className="text-sm font-black text-white font-mono">{phone}</span>
        </div>

        <FieldGroup>
          <Field>
            <FieldLabel htmlFor="customer-login-otp">Verification Code</FieldLabel>
            <InputGroup>
              <InputGroupAddon>
                <KeyIcon className="text-zinc-500" aria-hidden="true" />
              </InputGroupAddon>
              <InputGroupInput
                id="customer-login-otp"
                name="otp"
                type="text"
                maxLength={6}
                value={otpCode}
                onChange={(e) => setOtpCode(e.target.value.replace(/\D/g, ""))}
                placeholder="E.G. 123456"
                disabled={isPending}
                required
                className="font-mono text-sm tracking-widest"
              />
            </InputGroup>
          </Field>
        </FieldGroup>

        <Button
          type="submit"
          size="lg"
          disabled={isPending || otpCode.length !== 6}
          className="bg-brand-accent text-white hover:bg-brand-accent-hover font-black text-xs uppercase tracking-widest cursor-pointer mt-2"
        >
          {isPending && <Loader2Icon className="animate-spin text-white" />}
          VERIFY AND LOG IN
        </Button>
      </form>
    )
  }

  return (
    <form className="grid gap-5" onSubmit={handleRequestOTP} noValidate>
      <FieldGroup>
        <Field>
          <FieldLabel htmlFor="customer-login-phone">Mobile Number</FieldLabel>
          <InputGroup>
            <InputGroupAddon>
              <PhoneIcon className="text-zinc-500" aria-hidden="true" />
            </InputGroupAddon>
            <InputGroupInput
              id="customer-login-phone"
              name="phone"
              type="tel"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              placeholder="017XXXXXXXX"
              autoComplete="tel"
              disabled={isPending}
              required
            />
          </InputGroup>
        </Field>
      </FieldGroup>

      <Button
        type="submit"
        size="lg"
        disabled={isPending || !phone}
        className="bg-brand-accent text-white hover:bg-brand-accent-hover font-black text-xs uppercase tracking-widest cursor-pointer mt-2"
      >
        {isPending && <Loader2Icon className="animate-spin text-white" />}
        SEND VERIFICATION CODE
      </Button>
    </form>
  )
}
