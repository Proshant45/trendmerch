import Link from "next/link"

import { AuthShell } from "@/components/auth/auth-shell"
import { EmailLoginForm } from "@/features/auth/components/customer-auth-forms"
import { validateCustomerReturnTo, withCustomerReturnTo } from "@/lib/auth/return-to"

export default async function EmailLoginPage({ searchParams }: { searchParams: Promise<{ returnTo?: string }> }) {
  const returnTo = validateCustomerReturnTo((await searchParams).returnTo)
  return (
    <AuthShell title="Sign in with email" backHref={withCustomerReturnTo("/login", returnTo)} footer={<>No account yet? <Link href={withCustomerReturnTo("/register", returnTo)} className="font-semibold text-brand-accent-ink hover:underline">Create one</Link></>}>
      <EmailLoginForm returnTo={returnTo} />
    </AuthShell>
  )
}
