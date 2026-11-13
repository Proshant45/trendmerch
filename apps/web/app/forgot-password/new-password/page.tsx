import { AuthShell } from "@/components/auth/auth-shell"
import { NewPasswordForm } from "@/features/auth/components/customer-auth-forms"
import { validateCustomerReturnTo, withCustomerReturnTo } from "@/lib/auth/return-to"

export default async function NewPasswordPage({ searchParams }: { searchParams: Promise<{ returnTo?: string }> }) {
  const returnTo = validateCustomerReturnTo((await searchParams).returnTo)
  return (
    <AuthShell title="Choose a new password" backHref={withCustomerReturnTo("/forgot-password", returnTo)} backLabel="Restart recovery">
      <NewPasswordForm />
    </AuthShell>
  )
}
