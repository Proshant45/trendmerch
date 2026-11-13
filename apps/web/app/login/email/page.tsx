import Link from "next/link"

import { AuthShell } from "@/components/auth/auth-shell"
import { EmailLoginForm } from "@/features/auth/components/customer-auth-forms"
import { getCustomerAuthCapabilities } from "@/lib/api/customer"
import { validateCustomerReturnTo, withCustomerReturnTo } from "@/lib/auth/return-to"

export default async function EmailLoginPage({ searchParams }: { searchParams: Promise<{ returnTo?: string }> }) {
  const returnTo = validateCustomerReturnTo((await searchParams).returnTo)
  const capabilities = await getCustomerAuthCapabilities().catch(() => ({ email_password_enabled: true, phone_otp_enabled: false }))
  return (
    <AuthShell
      title="Sign in with email"
      backHref={capabilities.phone_otp_enabled ? withCustomerReturnTo("/login", returnTo) : undefined}
      footer={<>No account yet? <Link href={withCustomerReturnTo("/register", returnTo)} className="font-semibold text-brand-accent-ink hover:underline">Create one</Link></>}
    >
      <EmailLoginForm returnTo={returnTo} />
    </AuthShell>
  )
}
