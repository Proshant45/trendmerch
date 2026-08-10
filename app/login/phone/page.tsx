import Link from "next/link"
import { redirect } from "next/navigation"

import { AuthShell } from "@/components/auth/auth-shell"
import { OTPVerificationForm, PhoneRequestForm, ResendCode } from "@/features/auth/components/customer-auth-forms"
import { resendPhoneLoginAction } from "@/features/auth/actions/customer-session"
import { getCustomerAuthCapabilities } from "@/lib/api/customer"
import { CUSTOMER_PHONE_FLOW_COOKIE, getAuthFlowCookie, getAuthResendAt } from "@/lib/auth/customer-session"
import { validateCustomerReturnTo, withCustomerReturnTo } from "@/lib/auth/return-to"

function phoneDigits(phone: string | null) { return phone?.replace(/^\+880/, "") ?? "" }
function maskedPhone(phone: string) { return phone.length > 5 ? `${phone.slice(0, 6)} •••••• ${phone.slice(-2)}` : phone }

export default async function PhoneLoginPage({ searchParams }: { searchParams: Promise<{ returnTo?: string; step?: string }> }) {
  const query = await searchParams
  const returnTo = validateCustomerReturnTo(query.returnTo)
  const capabilities = await getCustomerAuthCapabilities().catch(() => ({ email_password_enabled: true, phone_otp_enabled: false }))
  if (!capabilities.phone_otp_enabled) redirect(withCustomerReturnTo("/login/email", returnTo))
  const phone = await getAuthFlowCookie(CUSTOMER_PHONE_FLOW_COOKIE)
  const verifying = query.step === "verify" && Boolean(phone)
  return (
    <AuthShell
      title={verifying ? "Check your phone" : "Sign in with phone"}
      description={verifying ? `Code sent to ${maskedPhone(phone ?? "your phone")}.` : undefined}
      backHref={verifying ? withCustomerReturnTo("/login/phone", returnTo) : withCustomerReturnTo("/login", returnTo)}
      backLabel={verifying ? "Change phone number" : undefined}
      footer={<>Prefer a password? <Link href={withCustomerReturnTo("/login/email", returnTo)} className="font-semibold text-brand-accent-ink hover:underline">Use email instead</Link></>}
    >
      {verifying ? <><OTPVerificationForm kind="phone" /><ResendCode availableAt={await getAuthResendAt()} action={resendPhoneLoginAction} /></> : <PhoneRequestForm returnTo={returnTo} defaultPhone={phoneDigits(phone)} />}
    </AuthShell>
  )
}
