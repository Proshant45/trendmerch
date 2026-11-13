import Link from "next/link"

import { AuthShell } from "@/components/auth/auth-shell"
import { RegisterForm } from "@/features/auth/components/customer-auth-forms"
import { CUSTOMER_REGISTRATION_DRAFT_COOKIE, getAuthFlowCookie } from "@/lib/auth/customer-session"
import { validateCustomerReturnTo, withCustomerReturnTo } from "@/lib/auth/return-to"

function registrationDraft(value: string | null) {
  if (!value) return undefined
  try { return JSON.parse(decodeURIComponent(value)) as Partial<Record<"name" | "email" | "phone", string>> } catch { return undefined }
}

export default async function RegisterPage({ searchParams }: { searchParams: Promise<{ returnTo?: string }> }) {
  const returnTo = validateCustomerReturnTo((await searchParams).returnTo)
  const draft = registrationDraft(await getAuthFlowCookie(CUSTOMER_REGISTRATION_DRAFT_COOKIE))
  return (
    <AuthShell title="Create your account" backHref={withCustomerReturnTo("/login", returnTo)} footer={<>Already registered? <Link href={withCustomerReturnTo("/login", returnTo)} className="font-semibold text-brand-accent-ink hover:underline">Sign in</Link></>}>
      <RegisterForm returnTo={returnTo} initialValues={draft} />
      <p className="mt-5 text-center text-xs leading-5 text-muted-foreground">By creating an account, you agree to the <Link href="/terms" className="font-semibold text-brand-accent-ink hover:underline">Terms of Service</Link>.</p>
    </AuthShell>
  )
}
