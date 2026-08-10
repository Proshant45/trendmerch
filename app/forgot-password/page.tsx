import { AuthShell } from "@/components/auth/auth-shell"
import { ForgotPasswordForm } from "@/features/auth/components/customer-auth-forms"
import { CUSTOMER_RESET_EMAIL_COOKIE, getAuthFlowCookie } from "@/lib/auth/customer-session"
import { validateCustomerReturnTo, withCustomerReturnTo } from "@/lib/auth/return-to"

export default async function ForgotPasswordPage({ searchParams }: { searchParams: Promise<{ returnTo?: string }> }) {
  const returnTo = validateCustomerReturnTo((await searchParams).returnTo)
  const email = (await getAuthFlowCookie(CUSTOMER_RESET_EMAIL_COOKIE)) ?? ""
  return (
    <AuthShell title="Reset your password" backHref={withCustomerReturnTo("/login/email", returnTo)} backLabel="Back to email sign in">
      <ForgotPasswordForm returnTo={returnTo} defaultEmail={email} />
    </AuthShell>
  )
}
